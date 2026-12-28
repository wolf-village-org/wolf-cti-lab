package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

const autoRules = "evidence-1"
const autoSchema = `
 CREATE TABLE IF NOT EXISTS auto_config(id INTEGER PRIMARY KEY CHECK(id=1), enabled INTEGER NOT NULL, version INTEGER NOT NULL, ran TEXT NOT NULL);
 INSERT OR IGNORE INTO auto_config VALUES(1,0,1,'');
 CREATE TABLE IF NOT EXISTS auto_articles(
 doc INTEGER PRIMARY KEY REFERENCES intel_articles(doc), status TEXT NOT NULL, reason TEXT NOT NULL,
 version INTEGER NOT NULL, previous INTEGER NOT NULL, refs TEXT NOT NULL, related TEXT NOT NULL, policy TEXT NOT NULL,
 updated TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS auto_checks(
 id TEXT NOT NULL, rev INTEGER NOT NULL, checked TEXT NOT NULL, policy TEXT NOT NULL, results TEXT NOT NULL,
 PRIMARY KEY(id,rev,policy), FOREIGN KEY(id,rev) REFERENCES revisions(id,rev));`

type autoCheck struct {
	Left, Right, Role, Entity, Strict, Expanded string
	Sources                                     []string
}

var autoRoles = []string{"Adversary", "Capability", "Infrastructure", "Victim"}

func vertices(e *Event) []*Feature {
	return []*Feature{&e.Adversary, &e.Capability, &e.Infrastructure, &e.Victim}
}

// Default questions are bounded and reproducible. No prerequisite, confidence
// or membership is invented. Each policy reads the same immutable revision.
func recordChecks(tx *sql.Tx, c Case, rev int) error {
	var done bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM auto_checks WHERE id=? AND rev=? AND policy=?)", c.ID, rev, autoRules).Scan(&done); err != nil || done {
		return err
	}
	checks := []autoCheck{}
	for i, e := range c.Events {
		if i >= 16 || (len(c.Events) > 1 && i+1 == len(c.Events)) {
			break
		}
		for j, f := range vertices(&e) {
			in := inferenceInput{Mode: "match", Left: e.ID, Role: autoRoles[j]}
			if len(c.Events) == 1 {
				if len(f.Entities) == 0 {
					continue
				}
				in.Mode = "feature"
				in.Entity = f.Entities[0]
			} else {
				in.Right = c.Events[i+1].ID
			}
			a, err := evaluate(c, rev, in)
			if err != nil {
				return err
			}
			in.Inferred = true
			b, err := evaluate(c, rev, in)
			if err != nil {
				return err
			}
			checks = append(checks, autoCheck{in.Left, in.Right, in.Role, in.Entity, string(a.Verdict), string(b.Verdict), b.Sources})
		}
	}
	data, err := json.Marshal(checks)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO auto_checks VALUES(?,?,?,?,?)", c.ID, rev, utcNow(), autoRules, string(data))
	return err
}

// Called in the same transaction for manual edits, source approvals and
// manual draft creation. There is no write-back from a verdict into a case.
func onCaseSaved(tx *sql.Tx, c Case, rev int) error {
	if rev == 1 && strings.HasPrefix(c.ID, "RSS-") {
		if _, err := tx.Exec(`UPDATE auto_articles SET status='manual', reason='手動でケースを作成', version=version+1,updated=? WHERE 'RSS-'||doc=? AND status IN ('review','dismissed','held','inbox')`, utcNow(), c.ID); err != nil {
			return err
		}
	}
	if rev > 1 && strings.HasPrefix(c.ID, "RSS-") {
		if _, err := tx.Exec(`UPDATE auto_articles SET status='manual', reason='手動でケースを更新', version=version+1,updated=? WHERE 'RSS-'||doc=? AND status='auto'`, utcNow(), c.ID); err != nil {
			return err
		}
	}
	var enabled bool
	if err := tx.QueryRow("SELECT enabled FROM auto_config").Scan(&enabled); err != nil || !enabled {
		return err
	}
	return recordChecks(tx, c, rev)
}

type autoArticle struct {
	Doc, Previous                                    int64
	Provider, Title, Status, Reason, Policy, Updated string
	Version, Revision                                int
	Refs, Related                                    []int64
}
type autoSource struct {
	id, previous                  int64
	provider, body, digest, rules string
	meta                          intelDoc
	draftResult
}

var uncertain = regexp.MustCompile(`(?i)\b(?:allegedly|reportedly|rumou?red|possibly|potential|likely|unlikely|suspected|unclear|uncertain|no|denies|disputed|falsely|according to|reprinted|republished|speculat\w*|attributed by|believe[ds]?|appears?|seems?|assess(?:ed)?|suggests?|attribution to)\b|とみられ|推定|推測|とされ|によると|転載|未確認|疑い|見られ|おそれ|示唆|と発表|ではない|ないと`)
var actorAction = regexp.MustCompile(`(?i)^(?: operators?)? (?:has |have )?(?:compromise[ds]?|demonstrated competency in|engineered|leveraged|impersonated|targeted|used|exploited|exploiting|deployed|conducted|accessed|sent|abused|stole|continues to rely on|is targeting)\b|^(?:が|は).{0,60}(?:悪用した|使用した|侵害した|実行した)`)
var explicitUse = regexp.MustCompile(`(?i)\b(?:deployed|used|leveraged|conducted|continues to rely on|exploited|exploiting)\b|使用した|悪用した`)

// Assess the whole original sentence, not a clipped excerpt that could omit
// a negation. The excerpt must identify one unambiguous sentence.
func statement(body, excerpt string) string {
	if excerpt == "" {
		return ""
	}
	var result string
	for _, line := range strings.Split(body, "\n") {
		if !strings.Contains(line, excerpt) {
			continue
		}
		for _, s := range sentenceBoundary.Split(line, -1) {
			if !strings.Contains(s, excerpt) {
				continue
			}
			if result != "" || negative.MatchString(s) || uncertain.MatchString(s) || backgroundOnly.MatchString(s) {
				return ""
			}
			result = strings.TrimSpace(s)
		}
	}
	return result
}

func nameOf(c Case, f *Feature) string {
	if len(f.Entities) != 1 {
		return ""
	}
	for _, x := range c.Entities {
		if x.ID == f.Entities[0] {
			return x.Name
		}
	}
	return ""
}
func proofOf(c Case, f *Feature) string {
	if len(f.Evidence) != 1 {
		return ""
	}
	for _, x := range c.Evidence {
		if x.ID == f.Evidence[0] {
			return x.Excerpt
		}
	}
	return ""
}
func directActor(s, name string) bool {
	if name == "" || s == "" {
		return false
	}
	hit, amb := identify(s)
	if amb || hit.label != name || strings.Count(s, name) != 1 {
		return false
	}
	before, after, _ := strings.Cut(s, name)
	return actorAction.MatchString(after) || strings.HasSuffix(before, "we attribute to ") || strings.HasSuffix(before, "exploitation by ")
}

// Additional explicit denials in the article take precedence over an
// affirmative passage picked by the extractor.
var disputedClaim = regexp.MustCompile(`(?i)\b(?:retract(?:ed|ion)?|misattribut\w*|incorrectly attributed|not (?:responsible|involved|attributed|linked)|no evidence (?:that|of|linking)|ruled out|unrelated to|false attribution|disputed)\b|誤認|誤り|取り消|撤回|関与を否定|関与していない`)

func disputed(body, name string) bool {
	if name == "" {
		return false
	}
	for _, line := range strings.Split(body, "\n") {
		if !strings.Contains(line, name) {
			continue
		}
		for _, s := range sentenceBoundary.Split(line, -1) {
			if strings.Contains(s, name) && (disputedClaim.MatchString(s) || strings.Contains(s, name+" did not ") || strings.Contains(s, name+" operators did not ")) {
				return true
			}
		}
	}
	return false
}

// Only the actor is shared across events. Category labels (e.g. residential
// proxy network) do not identify a particular resource or organization.
func (a *autoSource) assess() (Case, bool, []string) {
	c := a.Doc
	c.Events = slices.Clone(c.Events)
	c.Entities = slices.Clone(c.Entities)
	if _, _, ok := articleLocation(a.provider, a.meta.URL); !ok || a.rules != rulesVersion || a.digest == "" || len(c.Events) == 0 {
		return c, false, nil
	}
	var anchors []string
	for i := range c.Events {
		e := &c.Events[i]
		name := nameOf(c, &e.Adversary)
		subject := statement(a.body, proofOf(c, &e.Adversary))
		if !directActor(subject, name) || disputed(a.body, name) {
			return a.Doc, false, nil
		}
		for j, f := range vertices(e) {
			s := statement(a.body, proofOf(c, f))
			if f.Kind != "hypothesis" || !directActor(s, name) {
				continue
			}
			switch j {
			case 1:
				if !explicitUse.MatchString(s) || extractSentence(s).cap.label != nameOf(c, f) {
					continue
				}
				if ids := cvePattern.FindAllString(s, 2); len(ids) == 1 {
					anchors = append(anchors, norm(name)+"|"+strings.ToUpper(ids[0])+"|"+nameOf(c, f))
				}
				// The extractor allocates a fresh ID for generic labels in each section.
				// Only infer membership, never inequality from these local placeholders.
				if len(c.Events) > 1 {
					continue
				}
			case 2, 3:
				continue
			}
			f.Kind = "inferred"
			f.Reason = autoRules + " · 本文の同じ文で主体と行為を照合。出典に基づく推定。"
			for k, x := range c.Entities {
				if x.ID == f.Entities[0] {
					c.Entities[k].Notes = "本文から推定 · " + autoRules
				}
			}
		}
		if e.Adversary.Kind != "inferred" {
			return a.Doc, false, nil
		}
	}
	c.Notes = "本文から自動作成した下書き。推定の根拠は各頂点の引用に記録。発生日時は記事の公開日から補完していません。"
	return c, true, anchors
}

const latestArticle = ` NOT EXISTS(SELECT 1 FROM intel_docs v WHERE v.provider=d.provider AND v.origin=d.origin AND v.id>d.id)`

func loadAutoSource(tx *sql.Tx, after int64) (autoSource, error) {
	var a autoSource
	var meta, draft []byte
	err := tx.QueryRow(`SELECT a.doc,d.provider,d.data,a.body,a.digest,a.rules,a.draft,
 coalesce((SELECT max(p.id) FROM intel_docs p WHERE p.provider=d.provider AND p.origin=d.origin AND p.id<d.id
 AND EXISTS(SELECT 1 FROM revisions r WHERE r.id='RSS-'||p.id)),0)
 FROM intel_articles a JOIN intel_docs d ON d.id=a.doc WHERE a.doc>? AND d.provider IN ('google','jpcert') AND `+latestArticle+" ORDER BY a.doc LIMIT 1", after).Scan(&a.id, &a.provider, &meta, &a.body, &a.digest, &a.rules, &draft, &a.previous)
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(meta, &a.meta); err != nil {
		return a, err
	}
	if err = json.Unmarshal(draft, &a.draftResult); err != nil {
		return a, err
	}
	if a.digest != "" && hashBytes([]byte(a.body)) != a.digest {
		return a, fmt.Errorf("article %d digest mismatch", a.id)
	}
	return a, referenceMatches(tx, &a.draftResult)
}
func caseHead(tx *sql.Tx, id string) (int, []byte, error) {
	var rev int
	var doc []byte
	err := tx.QueryRow("SELECT rev,doc FROM revisions WHERE id=? ORDER BY rev DESC LIMIT 1", id).Scan(&rev, &doc)
	if err == sql.ErrNoRows {
		return 0, nil, nil
	}
	return rev, doc, err
}
func addDraft(tx *sql.Tx, c Case, rev int, actor string) error {
	if err := c.validate(); err != nil {
		return err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if _, err = tx.Exec("INSERT INTO revisions(id,rev,actor,doc) VALUES(?,?,?,?)", c.ID, rev, actor, string(b)); err != nil {
		return err
	}
	return recordChecks(tx, c, rev)
}

func decideArticle(tx *sql.Tx, a *autoSource) (autoArticle, []string, error) {
	item := autoArticle{Doc: a.id, Provider: a.provider, Previous: a.previous, Refs: []int64{}, Related: []int64{}}
	for _, m := range a.Matches {
		item.Refs = append(item.Refs, m.ID)
	}
	var prior, reason string
	err := tx.QueryRow("SELECT status,reason FROM auto_articles WHERE doc=?", a.id).Scan(&prior, &reason)
	if err != nil && err != sql.ErrNoRows {
		return item, nil, err
	}
	proposed, qualified, anchors := a.assess()
	id := fmt.Sprintf("RSS-%d", a.id)
	rev, raw, err := caseHead(tx, id)
	if err != nil {
		return item, nil, err
	}
	original, err := json.Marshal(a.Doc)
	if err != nil {
		return item, nil, err
	}
	switch {
	case prior == "dismissed" || prior == "manual" || prior == "held":
		item.Status, item.Reason = prior, reason
	case a.previous > 0:
		item.Status, item.Reason = "review", "登録済みの記事が更新されました。旧版の根拠を確認してください。"
	case rev > 0 && (rev != 1 || string(raw) != string(original) || !qualified):
		item.Status, item.Reason = "manual", "既存のケースを維持"
		if prior == "auto" {
			var actor string
			if err = tx.QueryRow("SELECT actor FROM revisions WHERE id=? AND rev=?", id, rev).Scan(&actor); err != nil {
				return item, nil, err
			}
			if actor == "automation" {
				item.Status, item.Reason = prior, reason
			}
		}
	case a.Screening != "draft":
		item.Status, item.Reason = "inbox", map[string]string{"partial": "手法のみ", "no_method": "手法を特定できません", "no_signal": "事象を示す表現を検出できません", "": "本文なし"}[a.Screening]
	case !qualified:
		item.Status, item.Reason = "review", "主体と行為の対応を本文で確認してください。"
		for _, event := range a.Doc.Events {
			if disputed(a.body, nameOf(a.Doc, &event.Adversary)) {
				item.Reason = "主体に関する否定・訂正の記述があります。"
				break
			}
		}
		if len(a.Doc.Events) > 0 && len(a.Doc.Events[0].Adversary.Entities) == 0 {
			item.Reason = "攻撃主体を抽出できませんでした。ケースに残すか選んでください。"
		}
	default:
		if rev == 1 {
			if err = recordChecks(tx, a.Doc, rev); err != nil {
				return item, nil, err
			}
		}
		if err = addDraft(tx, proposed, rev+1, "automation"); err != nil {
			return item, nil, err
		}
		if _, err = tx.Exec(auditInsert, "automation", "intel.auto.draft", id, fmt.Sprintf("doc/%d · %s", a.id, autoRules)); err != nil {
			return item, nil, err
		}
		item.Status, item.Reason = "auto", "本文で主体と行為を照合"
	}
	return item, anchors, nil
}

// Only record a possible second publisher. A normalized name, a shared ATT&CK
// technique or a CVE by itself never proves independent corroboration.
type autoAnchor struct {
	index                    int
	provider, body, sentence string
}

func processArticles(tx *sql.Tx, force bool) error {
	var enabled bool
	if err := tx.QueryRow("SELECT enabled FROM auto_config").Scan(&enabled); err != nil || !enabled && !force {
		return err
	}
	var items []autoArticle
	groups := map[string][]autoAnchor{}
	var last int64
	for {
		a, err := loadAutoSource(tx, last)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			return err
		}
		last = a.id
		item, anchors, err := decideArticle(tx, &a)
		if err != nil {
			return err
		}
		if item.Status == "auto" || item.Status == "manual" {
			for _, key := range anchors {
				sig := autoAnchor{len(items), a.provider, hashBytes([]byte(norm(a.body))), ""}
				for _, e := range a.Doc.Events {
					s := statement(a.body, proofOf(a.Doc, &e.Capability))
					if strings.Contains(strings.ToUpper(s), strings.Split(key, "|")[1]) {
						sig.sentence = norm(s)
						break
					}
				}
				if sig.sentence != "" {
					groups[key] = append(groups[key], sig)
				}
			}
		}
		items = append(items, item)
	}
	for _, group := range groups {
		for _, x := range group {
			for _, y := range group {
				if x.provider != y.provider && x.body != y.body && x.sentence != y.sentence {
					row := &items[x.index]
					row.Related = append(row.Related, items[y.index].Doc)
				}
			}
		}
	}
	now := utcNow()
	for _, item := range items {
		slices.Sort(item.Related)
		links, _ := json.Marshal(slices.Compact(item.Related))
		refs, _ := json.Marshal(item.Refs)
		_, err := tx.Exec(`INSERT INTO auto_articles(doc,status,reason,version,previous,refs,related,policy,updated) VALUES(?,?,?,1,?,?,?,?,?)
   ON CONFLICT(doc) DO UPDATE SET version=version+1,status=excluded.status,reason=excluded.reason,previous=excluded.previous,
   refs=excluded.refs,related=excluded.related,policy=excluded.policy,updated=excluded.updated
   WHERE (status,reason,previous,refs,related,policy)<>(excluded.status,excluded.reason,excluded.previous,excluded.refs,excluded.related,excluded.policy)`,
			item.Doc, item.Status, item.Reason, item.Previous, string(refs), string(links), autoRules, now)
		if err != nil {
			return err
		}
	}
	// Catch up on current revisions following a pause. Never regenerate old
	// user decisions, reports, or case revisions.
	for {
		var rev int
		var id string
		var raw []byte
		err := tx.QueryRow(`SELECT id,rev,doc FROM revisions r WHERE rev=(SELECT max(rev) FROM revisions WHERE id=r.id)
  AND NOT EXISTS(SELECT 1 FROM auto_checks h WHERE h.id=r.id AND h.rev=r.rev AND policy=?) LIMIT 1`, autoRules).Scan(&id, &rev, &raw)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			return err
		}
		var c Case
		if err = json.Unmarshal(raw, &c); err != nil {
			return err
		}
		if c.ID != id {
			return fmt.Errorf("case id mismatch")
		}
		if err = recordChecks(tx, c, rev); err != nil {
			return err
		}
	}
	_, err := tx.Exec("UPDATE auto_config SET ran=?", now)
	return err
}

type autoState struct {
	Enabled     bool
	Version     int
	Ran, Policy string
	Items       []autoArticle
}

func automationState(tx *sql.Tx) (autoState, error) {
	out := autoState{Policy: autoRules, Items: []autoArticle{}}
	if err := tx.QueryRow("SELECT enabled,version,ran FROM auto_config").Scan(&out.Enabled, &out.Version, &out.Ran); err != nil {
		return out, err
	}
	rows, err := tx.Query(`SELECT q.doc,d.provider,json_extract(d.data,'$.Title'),q.status,q.reason,q.version,q.previous,q.refs,q.related,q.policy,q.updated,
 coalesce((SELECT max(rev) FROM revisions WHERE id='RSS-'||q.doc),0)
 FROM auto_articles q JOIN intel_docs d ON d.id=q.doc WHERE ` + latestArticle + " ORDER BY q.doc DESC")
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var a autoArticle
		var refs, links []byte
		if err = rows.Scan(&a.Doc, &a.Provider, &a.Title, &a.Status, &a.Reason, &a.Version, &a.Previous, &refs, &links, &a.Policy, &a.Updated, &a.Revision); err != nil {
			return out, err
		}
		if err = json.Unmarshal(refs, &a.Refs); err != nil {
			return out, err
		}
		if err = json.Unmarshal(links, &a.Related); err != nil {
			return out, err
		}
		out.Items = append(out.Items, a)
	}
	return out, rows.Err()
}
func (l *lab) autoHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := l.db.QueryContext(r.Context(), `SELECT rev,checked,policy,results FROM auto_checks WHERE id=? ORDER BY rev DESC,checked DESC LIMIT 50`, r.PathValue("id"))
	if err != nil {
		internal(w, err)
		return
	}
	defer rows.Close()
	type entry struct {
		Revision   int
		At, Policy string
		Checks     json.RawMessage
	}
	out := []entry{}
	for rows.Next() {
		var x entry
		var raw string
		if err = rows.Scan(&x.Revision, &x.At, &x.Policy, &raw); err != nil {
			internal(w, err)
			return
		}
		x.Checks = json.RawMessage(raw)
		out = append(out, x)
	}
	if err = rows.Err(); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, out)
}
func (l *lab) automation(w http.ResponseWriter, r *http.Request) {
	actor := l.auth.identity(r)
	var v struct {
		Action            string
		Doc               int64
		Version, Revision int
		Enabled           bool
	}
	write := r.Method == "POST"
	if write {
		if !input(w, r, &v) {
			return
		}
		if actor.Role != "admin" && (actor.Role != "analyst" || v.Action == "configure" || v.Action == "run") {
			fail(w, 403, "管理者権限が必要です。")
			return
		}
	}
	tx, err := l.db.BeginTx(r.Context(), nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	if write {
		detail := autoRules
		target := "workspace"
		switch v.Action {
		case "configure", "run":
			if v.Action == "configure" {
				res, e := tx.Exec("UPDATE auto_config SET version=version+1,enabled=? WHERE version=?", v.Enabled, v.Version)
				if e != nil {
					internal(w, e)
					return
				}
				if n, _ := res.RowsAffected(); n != 1 {
					fail(w, 412, "設定が更新されました")
					return
				}
				detail = fmt.Sprintf("enabled=%t", v.Enabled)
			}
			if err = processArticles(tx, v.Action == "run"); err != nil {
				internal(w, err)
				return
			}
		case "draft", "dismiss", "resolve", "reopen":
			if v.Doc < 1 {
				fail(w, 400, "invalid article")
				return
			}
			target = fmt.Sprintf("doc/%d", v.Doc)
			var state string
			var version, rev int
			var raw []byte
			err = tx.QueryRow(`SELECT q.status,q.version,a.draft,coalesce((SELECT max(rev) FROM revisions WHERE id='RSS-'||q.doc),0)
    FROM auto_articles q JOIN intel_articles a ON a.doc=q.doc JOIN intel_docs d ON d.id=q.doc WHERE q.doc=? AND `+latestArticle, v.Doc).Scan(&state, &version, &raw, &rev)
			if err != nil && err != sql.ErrNoRows {
				internal(w, err)
				return
			}
			review := state == "review" || state == "held"
			if err != nil || version != v.Version || rev != v.Revision || review == (v.Action == "reopen") {
				fail(w, 412, "状態が変わりました")
				return
			}
			status, reason := "dismissed", "見送り"
			switch v.Action {
			case "draft":
				var d draftResult
				if rev != 0 || json.Unmarshal(raw, &d) != nil || d.Doc.ID != fmt.Sprintf("RSS-%d", v.Doc) || len(d.Doc.Events) == 0 {
					fail(w, 409, "下書きを作成できません")
					return
				}
				if err = addDraft(tx, d.Doc, 1, actor.ID); err != nil {
					internal(w, err)
					return
				}
				status, reason = "manual", "手動でケースを作成"
			case "resolve":
				if rev == 0 {
					fail(w, 409, "ケースがありません")
					return
				}
				status, reason = "manual", "確認済み"
			case "reopen":
				status, reason = "held", "手動でレビューに追加"
			case "dismiss":
				if rev != 0 {
					fail(w, 409, "登録済みです")
					return
				}
			}
			if _, err = tx.Exec("UPDATE auto_articles SET status=?,reason=?,version=version+1,updated=? WHERE doc=?", status, reason, utcNow(), v.Doc); err != nil {
				internal(w, err)
				return
			}
		default:
			fail(w, 422, "unknown action")
			return
		}
		if _, err = tx.Exec(auditInsert, actor.ID, "intel.auto."+v.Action, target, detail); err != nil {
			internal(w, err)
			return
		}
	}
	out, err := automationState(tx)
	if err != nil {
		internal(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, out)
}
