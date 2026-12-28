package main

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// No user-controlled fetch URL or submission of lab data to third parties.
type feedSpec struct {
	Name, URL string
	Minutes   int
}

var feedDefs = map[string]feedSpec{
	"jpcert": {"JPCERT/CC", "https://www.jpcert.or.jp/rss/jpcert.rdf", 60},
	"google": {"Google Threat Intelligence", "https://feeds.feedburner.com/threatintelligence/pvexyqv7v0v", 60},
	"attack": {"MITRE ATT&CK Enterprise", "https://raw.githubusercontent.com/mitre-attack/attack-stix-data/master/enterprise-attack/enterprise-attack.json", 10080},
	"kev":    {"CISA KEV", "https://raw.githubusercontent.com/cisagov/kev-data/develop/known_exploited_vulnerabilities.json", 360},
	"epss":   {"FIRST EPSS", "https://epss.empiricalsecurity.com/epss_scores-current.csv.gz", 1440},
}

type feedInfo struct {
	ID, Name                string
	Enabled                 bool
	Minutes, Version, Count int
	Due, Bytes              int64
}
type feedJob struct {
	ID, Seen, Added                                   int
	Source, Actor, Started, Finished, Status, Message string
}

func (l *lab) feeds(w http.ResponseWriter, r *http.Request) {
	out := struct {
		Feeds []feedInfo
		Jobs  []feedJob
	}{Jobs: []feedJob{}}
	rows, err := l.db.Query(`SELECT f.id,enabled,minutes,due,version,count(d.id),coalesce(sum(size),0)
 FROM intel_feeds f LEFT JOIN intel_docs d ON d.provider=f.id GROUP BY f.id ORDER BY f.id`)
	if err != nil {
		internal(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var f feedInfo
		if err = rows.Scan(&f.ID, &f.Enabled, &f.Minutes, &f.Due, &f.Version, &f.Count, &f.Bytes); err != nil {
			internal(w, err)
			return
		}
		f.Name = feedDefs[f.ID].Name
		out.Feeds = append(out.Feeds, f)
	}
	if err = rows.Err(); err != nil {
		internal(w, err)
		return
	}
	jobs, err := l.db.Query("SELECT id,source,actor,started,finished,status,seen,added,message FROM intel_jobs ORDER BY id DESC LIMIT 30")
	if err != nil {
		internal(w, err)
		return
	}
	defer jobs.Close()
	for jobs.Next() {
		var j feedJob
		if err = jobs.Scan(&j.ID, &j.Source, &j.Actor, &j.Started, &j.Finished, &j.Status, &j.Seen, &j.Added, &j.Message); err != nil {
			internal(w, err)
			return
		}
		out.Jobs = append(out.Jobs, j)
	}
	if err = jobs.Err(); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, out)
}
func (l *lab) configureFeed(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("source")
	var x struct {
		Enabled          bool
		Minutes, Version int
	}
	if !input(w, r, &x) {
		return
	}
	if _, ok := feedDefs[id]; !ok || x.Minutes < 60 || x.Minutes > 43200 {
		fail(w, 422, "unknown source or interval outside 60–43200 minutes")
		return
	}
	l.collectMu.Lock()
	defer l.collectMu.Unlock()
	if l.applyAdmin(w, logEntry{Actor: l.auth.identity(r).ID, Action: "intel.schedule", Target: id, Detail: fmt.Sprintf("enabled=%t interval=%d", x.Enabled, x.Minutes)},
		"UPDATE intel_feeds SET enabled=?,minutes=?,version=version+1,due=0 WHERE id=? AND version=?", x.Enabled, x.Minutes, id, x.Version) {
		w.WriteHeader(204)
	}
}
func (l *lab) runFeed(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("source")
	if _, ok := feedDefs[id]; !ok {
		fail(w, 404, "unknown source")
		return
	}
	if e := l.startFeed(id, l.auth.identity(r).ID); e != nil {
		fail(w, 409, e.Error())
		return
	}
	send(w, 202, "started")
}
func (l *lab) scheduleFeeds() {
	l.workers.Go(func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			var id string
			if err := l.db.QueryRow("SELECT id FROM intel_feeds WHERE enabled=1 AND due<=unixepoch() ORDER BY due,id LIMIT 1").Scan(&id); err == nil {
				if e := l.startFeed(id, "scheduler"); e != nil {
					log.Print(e)
				}
			}
			select {
			case <-l.feedCtx.Done():
				return
			case <-tick.C:
			}
		}
	})
}
func (l *lab) startFeed(id, actor string) error {
	l.collectMu.Lock()
	defer l.collectMu.Unlock()
	tx, e := l.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var running int
	if e = tx.QueryRow("SELECT count(*) FROM intel_jobs WHERE status='running'").Scan(&running); e != nil {
		return e
	}
	if running > 0 {
		return errors.New("another collection is running")
	}
	if _, ok := feedDefs[id]; !ok {
		return errors.New("unknown source")
	}
	res, e := tx.Exec("UPDATE intel_feeds SET due=unixepoch()+60*minutes WHERE id=? AND (?!='scheduler' OR (enabled=1 AND due<=unixepoch()))", id, actor)
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	res, e = tx.Exec("INSERT INTO intel_jobs(source,actor) VALUES(?,?)", id, actor)
	if e != nil {
		return e
	}
	job, e := res.LastInsertId()
	if e != nil {
		return e
	}
	if _, e = tx.Exec(auditInsert, actor, "intel.collect", id, fmt.Sprint(job)); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	l.workers.Go(func() {
		docs, err := l.downloadFeed(l.feedCtx, id)
		if err == nil {
			err = l.finishFeed(job, id, actor, docs)
		}
		if err != nil {
			if _, e := l.db.Exec("UPDATE intel_jobs SET status='failed',finished=CURRENT_TIMESTAMP,message=? WHERE id=?", truncate(err.Error(), 400), job); e != nil {
				log.Print(e)
			}
		}
	})
	return nil
}
func (l *lab) finishFeed(job int64, id, actor string, docs []intelDoc) error {
	tx, e := l.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	n, e := saveDocs(tx, id, actor, docs)
	if e != nil {
		return e
	}
	if e = processArticles(tx, false); e != nil {
		return e
	}
	if _, e = tx.Exec("UPDATE intel_jobs SET status='done',finished=CURRENT_TIMESTAMP,seen=?,added=?,message=? WHERE id=?", len(docs), n, articleMessage(docs), job); e != nil {
		return e
	}
	return tx.Commit()
}
func (l *lab) downloadFeed(ctx context.Context, id string) ([]intelDoc, error) {
	spec := feedDefs[id]
	if id == "epss" {
		wanted, e := l.trackedCVEs()
		if e != nil {
			return nil, e
		}
		if len(wanted) == 0 {
			return nil, nil
		}
		return fetchFeed(ctx, id, spec, wanted)
	}
	return fetchFeed(ctx, id, spec, nil)
}
func fetchFeed(ctx context.Context, id string, spec feedSpec, wanted map[string]bool) ([]intelDoc, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, spec.URL, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "WOLF-CTI-Lab/1.0 research feed reader")
	client := http.Client{Transport: publicTransport, Timeout: 100 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || r.URL.Scheme != "https" || r.URL.Host != req.URL.Host || r.URL.User != nil {
			return errors.New("unexpected redirect")
		}
		return nil
	}}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}
	var rdr io.Reader = res.Body
	if id == "epss" {
		gz, e := gzip.NewReader(io.LimitReader(res.Body, 32<<20))
		if e != nil {
			return nil, e
		}
		defer gz.Close()
		rdr = gz
	}
	limit := &io.LimitedReader{R: rdr, N: 96 << 20}
	var docs []intelDoc
	switch id {
	case "jpcert", "google":
		limit.N = 16 << 20
		docs, e = readRSS(limit, spec.Name)
		if e == nil {
			e = prepareArticles(ctx, id, docs)
		}
	case "attack":
		docs, e = readAttack(limit)
	case "kev":
		docs, e = readKEV(limit)
	case "epss":
		docs, e = readEPSS(limit, wanted)
	}
	if e != nil {
		return nil, e
	}
	if limit.N <= 0 || len(docs) == 0 && id != "epss" {
		return nil, errors.New("empty or oversized feed")
	}
	return docs, nil
}

var markup = regexp.MustCompile("(?s)<[^>]*>")

func readRSS(r io.Reader, source string) ([]intelDoc, error) {
	var out []intelDoc
	d := xml.NewDecoder(r)
	for {
		t, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		el, ok := t.(xml.StartElement)
		if !ok || el.Name.Local != "item" {
			continue
		}
		var v struct {
			Title   string `xml:"title"`
			Link    string `xml:"link"`
			Date    string `xml:"date"`
			Pub     string `xml:"pubDate"`
			Desc    string `xml:"description"`
			Content string `xml:"encoded"`
		}
		if e = d.DecodeElement(&v, &el); e != nil {
			return nil, e
		}
		if v.Date == "" {
			v.Date = v.Pub
		}
		summary := truncate(cleanText(html.UnescapeString(markup.ReplaceAllString(v.Desc, " "))), 1600)
		var body string
		if source == feedDefs["google"].Name {
			raw := v.Content
			if len(v.Desc) > len(raw) {
				raw = v.Desc
			}
			body = articleText([]byte(raw), "", true)
		}
		out = append(out, intelDoc{Source: source, Title: v.Title, URL: v.Link, Published: v.Date, Summary: summary, body: body})
		if len(out) > 2000 {
			return nil, errors.New("RSS item limit exceeded")
		}
	}
	return out, nil
}

func readKEV(r io.Reader) ([]intelDoc, error) {
	var cat struct {
		Vulnerabilities []struct{ CveID, VendorProject, Product, VulnerabilityName, DateAdded, ShortDescription string }
	}
	if e := json.NewDecoder(r).Decode(&cat); e != nil {
		return nil, e
	}
	out := make([]intelDoc, 0, len(cat.Vulnerabilities))
	for _, v := range cat.Vulnerabilities {
		if !cvePattern.MatchString(v.CveID) {
			return nil, errors.New("invalid KEV identifier")
		}
		out = append(out, intelDoc{Title: v.CveID + " · " + v.VulnerabilityName, Source: feedDefs["kev"].Name, Published: v.DateAdded, URL: "https://www.cisa.gov/known-exploited-vulnerabilities-catalog?search_api_fulltext=" + v.CveID, Summary: "KEV 掲載日 " + v.DateAdded + " · " + v.VendorProject + " / " + v.Product + "\n" + v.ShortDescription, Terms: []string{v.CveID}})
	}
	return out, nil
}

var cvePattern = regexp.MustCompile("(?i)\\bCVE-[0-9]{4}-[0-9]{4,12}\\b")

func (l *lab) trackedCVEs() (map[string]bool, error) {
	rows, e := l.db.Query(`SELECT doc FROM revisions a WHERE rev=(SELECT max(rev) FROM revisions WHERE id=a.id)
 UNION ALL SELECT coalesce(json_extract(a.draft,'$.Terms'),'[]') FROM intel_articles a
 JOIN intel_docs d ON d.id=a.doc
 WHERE a.digest<>'' AND NOT EXISTS(SELECT 1 FROM intel_docs v WHERE v.provider=d.provider AND v.origin=d.origin AND v.id>d.id)`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var s string
		if e = rows.Scan(&s); e != nil {
			return nil, e
		}
		for _, id := range cvePattern.FindAllString(s, -1) {
			out[strings.ToUpper(id)] = true
		}
	}
	return out, rows.Err()
}
func readEPSS(r io.Reader, wanted map[string]bool) ([]intelDoc, error) {
	rd := csv.NewReader(r)
	h, e := rd.Read()
	if e != nil || len(h) < 2 || !strings.HasPrefix(h[1], "score_date:") {
		return nil, errors.New("EPSS score date missing")
	}
	date, e := canonicalDate(strings.TrimPrefix(h[1], "score_date:"))
	if e != nil || date == "" {
		return nil, errors.New("invalid EPSS score date")
	}
	rd.FieldsPerRecord = 3
	h, e = rd.Read()
	if e != nil || strings.Join(h, ",") != "cve,epss,percentile" {
		return nil, errors.New("invalid EPSS header")
	}
	var out []intelDoc
	for {
		row, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if !wanted[row[0]] {
			continue
		}
		for _, v := range row[1:] {
			f, err := strconv.ParseFloat(v, 64)
			if err != nil || !(f >= 0 && f <= 1) {
				return nil, errors.New("invalid EPSS score")
			}
		}
		out = append(out, intelDoc{Title: row[0] + " · EPSS " + row[1], Source: feedDefs["epss"].Name, Published: date, Summary: "Score " + row[1] + " · percentile " + row[2] + " · " + date, Terms: []string{row[0]}, URL: "https://api.first.org/data/v1/epss?cve=" + row[0] + "&date=" + date[:10]})
	}
	return out, nil
}

// Decode a STIX bundle object by object so the raw Enterprise bundle is not retained in RAM.
func readAttack(r io.Reader) ([]intelDoc, error) {
	dec := json.NewDecoder(r)
	if t, e := dec.Token(); e != nil || t != json.Delim('{') {
		return nil, errors.New("invalid STIX bundle")
	}
	refs := map[string]string{}
	type relation struct{ from, to string }
	var edges []relation
	var out []intelDoc
	var keys []string
	for dec.More() {
		key, e := dec.Token()
		if e != nil {
			return nil, e
		}
		if key != "objects" {
			var unused json.RawMessage
			if e = dec.Decode(&unused); e != nil {
				return nil, e
			}
			continue
		}
		if t, e := dec.Token(); e != nil || t != json.Delim('[') {
			return nil, errors.New("invalid STIX objects")
		}
		for dec.More() {
			var v struct {
				Type, ID, Name, Description, Modified string
				Revoked                               bool
				Deprecated                            bool `json:"x_mitre_deprecated"`
				Aliases                               []string
				Other                                 []string `json:"x_mitre_aliases"`
				Refs                                  []struct {
					Ext    string `json:"external_id"`
					URL    string
					Source string `json:"source_name"`
				} `json:"external_references"`
				Relation string `json:"relationship_type"`
				From     string `json:"source_ref"`
				To       string `json:"target_ref"`
			}
			if e = dec.Decode(&v); e != nil {
				return nil, e
			}
			if v.Deprecated || v.Revoked {
				continue
			}
			switch v.Type {
			case "relationship":
				if v.Relation == "uses" {
					edges = append(edges, relation{v.From, v.To})
				}
				continue
			case "intrusion-set", "campaign", "attack-pattern", "malware", "tool":
			default:
				continue
			}
			for _, a := range v.Refs {
				if a.Source != "mitre-attack" || a.Ext == "" {
					continue
				}
				refs[v.ID] = a.Ext
				keys = append(keys, v.ID)
				terms := append(append([]string{v.Name, a.Ext}, v.Aliases...), v.Other...)
				out = append(out, intelDoc{Title: a.Ext + " · " + v.Name, Source: feedDefs["attack"].Name, URL: a.URL, Published: v.Modified, Terms: terms, Summary: v.Type + " · " + truncate(cleanText(v.Description), 1700)})
				break
			}
		}
		if _, e = dec.Token(); e != nil {
			return nil, e
		}
	}
	if _, e := dec.Token(); e != nil {
		return nil, e
	}
	related := map[string][]string{}
	for _, edge := range edges {
		if refs[edge.from] != "" && refs[edge.to] != "" {
			related[edge.from] = append(related[edge.from], refs[edge.to])
		}
	}
	for i, id := range keys {
		out[i].Related = related[id]
	}
	return out, nil
}
