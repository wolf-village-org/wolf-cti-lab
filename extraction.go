package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const rulesVersion = "diamond-2"

var attID = regexp.MustCompile(`(?i)\b(?:T[0-9]{4}(?:\.[0-9]{3})?|G[0-9]{4})\b`)
var sectionHead = regexp.MustCompile(`(?i)^(?:case study|incident|case|事例|事案)\s*([0-9]{1,2})(?:$|\s|[-:：.])`)
var endHead = regexp.MustCompile(`(?i)^(?:outlook|appendix|references|indicators of compromise|recommendations|mitigation|remediation|detection|対策|参考情報|参考文献|推奨事項)(?:$|\s|[:：])`)
var aliasList = regexp.MustCompile(`(?i)(?:formerly tracked as|formerly known as|also known as|aka|旧称|別名)[ ：:]+([^\n);。（]{2,100})`)

// Treat explicit reports differently from risk, simulation and advisory language.
var negative = regexp.MustCompile(`(?i)\b(?:no (?:known |reported |confirmed |direct |clear )?(?:evidence|indications?|signs?|attacks?|incidents?|active exploitation|exploitation|compromises?|victims?)|not|never|prevent(?:ing|ion)?|hypothetical|could|would|might|may|can|if|unconfirmed|simulation|simulated|exercise|training|example only|potentially|likely impacted|denied|without evidence|proof.of.concept)\b|未確認|確認されていな|確認されておら|確認でき|確認していません|未遂の可能性|確認されず|確認できず|観測されず|観測していません|報告されていません|確認はされていな|確認されませんでした|確認しておらず|確認していな|ありません|報告はな|観測されていません|確認されていません|悪用は未|悪用されていな|認められない|観測されていな|観測されておら|観測していな|されなかった|否定|可能性|仮定|想定訓練|演習|訓練|実証実験|おそれ|恐れが|した場合|された場合|例示`)
var activeUse = regexp.MustCompile(`(?i)\b(?:(?:active|renewed mass|widespread|observed|confirmed|detected|ongoing|identified|reported)(?:,? in.the.wild)? exploitation|(?:exploited|exploiting) (?:a |an |the |this )?(?:CVE-[0-9]|vulnerabilit|zero.day|flaw)|exploited in the wild|(?:exploitation|exploitation attempts?) (?:was |were |has been |have been )?(?:observed|confirmed|reported|detected))|悪用(?:した攻撃|の試み|による侵入|が急速に拡大|[をが](?:確認|観測|検知|報告))|悪用されていることを(?:確認|観測)`)
var incidentSignal = regexp.MustCompile(`(?i)\b(?:investigated|responded to|incident at|incidents? (?:involving|affecting)|attribut(?:ed|e) (?:this activity )?to|(?:identified|observed|confirmed|detected|reported) (?:an? |the )?(?:attack|intrusion|campaign|incident|compromise|abuse|malicious)|(?:observed|identified|detected).{0,100}(?:exploiting|abusing|targeting|stealing|using|deploying|impersonating)|(?:an |in |during |[0-9] |these |multiple |recent )intrusions?|targeted|impersonated|attacked|breached|stole|sent|conducted|deployed|hijacked|compromised|infected|abused|enrolled|distributed|(?:is|are|was|were) (?:actively )?targeting|(?:actively )?conducting compromises?|to target|(?:engineered|designed) (?:an? )?custom.{0,32}malware|(?:used|leveraged) .{0,90}to (?:target|compromise|attack|steal))\b|被害(?:を受け|が発生|を確認)|(?:侵害|不正アクセス|攻撃|侵入|情報窃取|感染|被害)(?:の発生)?[をが](?:確認|観測|報告|検知|発生)|標的とした攻撃|狙った攻撃|攻撃が行われ|侵害された|被害に遭|攻撃を受け`)

var numberedActor = regexp.MustCompile(`\b(?:APT[0-9]{1,3}|UNC[0-9]{3,6})\b`)
var actorName = regexp.MustCompile(`\b([A-Z]{3,14} [A-Z]{3,14}) (?:operators|leveraged|impersonated|compromised|targeted|used|demonstrated|exploited|exploiting|deployed|conducted|accessed|sent|abused|stole|engineered|tactics|threat cluster)\b`)
var actorLabel = regexp.MustCompile(`(?:\b[Gg]roup|\b[Aa]ctor|\b[Cc]luster|[Tt]rack(?:s|ed|ing)? (?:this (?:activity|cluster) )?as|[Aa]ttribut(?:ed|e) to|攻撃グループ|攻撃者)[ ：:「『]+([A-Z][A-Za-z0-9-]{2,20}(?: [A-Z]{3,18}\b)?)(?:[」』 、がはによ]|$|[(),.])`)
var actorBefore = regexp.MustCompile(`\b([A-Z]{3,14} [A-Z]{3,14}), (?:a|an) .{0,70}(?:threat actor|espionage group)\b`)
var former = regexp.MustCompile(`(?i)\((?:formerly|previously|also known as|tracked as|aka|旧称|別名)[^()\n]{1,170}\)`)

type detectionRule struct {
	phrase       *regexp.Regexp
	label, alias string
}

func rule(pattern, name, alias string) detectionRule {
	return detectionRule{regexp.MustCompile("(?i)" + pattern), name, alias}
}

var capabilityRules = []detectionRule{
	rule(`(?:social engineering|ソーシャルエンジニアリング)`, "ソーシャルエンジニアリング", ""),
	rule(`voice phishing|\bvishing\b|電話(?:を用いた|による|での)フィッシング`, "音声フィッシング", "Spearphishing Voice"),
	rule(`(?:software |ソフトウェア)?(?:supply.chain (?:compromise|tampering|attacks?)|サプライチェーン攻撃)`, "サプライチェーン侵害", "Supply Chain Compromise"),
	rule(`\b(?:botnet|backdoor|bootkit)s?\b|ボットネット|バックドア`, "バックドア・ボットネット関連の活動", ""),
	rule(`\bLLMjacking\b|hijacked .{0,60}access to large language models`, "LLM 利用権限の不正使用", ""),
	rule(`\b(?:data theft extortion|extortion campaign|data extortion)\b|データ窃取による恐喝`, "データ窃取を伴う恐喝", ""),
	rule(`(?:deployed|distributed|used|leveraged|custom(?:ized)?|delivered).{0,50}\bmalware\b|マルウェア(?:を配布|に感染|を使用)`, "マルウェアの使用", ""),
	rule(`\b(?:data theft|stole (?:data|information)|exfiltrating|exfiltrated (?:a|an|the|[0-9]+)\b)\b|情報(?:の)?窃取`, "情報窃取", ""),
	rule(`(?:abusing|weaponizing|abused).{0,65}agentic (?:pentesting )?frameworks?`, "自律型ツールの悪用", ""),
	rule(`(?:MFA|multi.factor authentication).{0,35}(?:fatigue|repeated prompts)|MFA疲労|認証通知.{0,12}(?:連続|繰り返)`, "MFA 通知の反復", "Multi-Factor Authentication Request Generation"),
	rule(`(?:messaging (?:app|platform|service)|メッセージアプリ).{0,300}(?:phishing|フィッシング)|(?:phishing|フィッシング).{0,240}(?:messaging (?:app|platform|service)|メッセージアプリ)`, "アプリ経由のフィッシング", "Spearphishing via Service"),
	rule(`spear.?phishing|標的型メール`, "標的型フィッシング", "Phishing"),
	rule(`phishing (?:link|email|message)|フィッシング(?:メール|サイト|リンク)`, "フィッシング", "Phishing"),
	rule(`\bransomware\b|ランサムウェア`, "ランサムウェア", ""),
	rule(`\b(?:impersonated|impersonation)\b|なりすまし`, "なりすまし", "Impersonation"),
	rule(`stolen credentials|窃取した認証情報`, "認証情報の悪用", "Valid Accounts"),
}
var infraRules = []detectionRule{
	rule(`\b(?:C2|command.and.control) (?:infrastructure|domains?|servers?)\b|指令サーバー?`, "外部制御サーバー", ""),
	rule(`\bcompromised,? (?:trusted )?websites?\b|改ざんされた(?:ウェブ)?サイト`, "侵害されたサイト", ""),
	rule(`residential prox(?:y|ies)|住宅用プロキシ`, "住宅用プロキシ網", ""),
	rule(`messaging (?:app|platform|service)|メッセージアプリ`, "メッセージアプリ", ""),
	rule(`command.and.control (?:servers?|infrastructure)|C2サーバー?`, "外部制御サーバー", ""),
	rule(`(?:phishing|偽装|フィッシング)(?: website| site|サイト)`, "フィッシングサイト", ""),
}
var victimRules = []detectionRule{
	rule(`国内組織|日本の組織`, "国内組織", ""),
	rule(`\b(?:corporate|enterprise|company) employees\b|企業の従業員`, "企業の従業員", ""),
	rule(`\b(?:customers?|clients?) of (?:a |the )?bank\b|銀行の顧客`, "銀行の顧客", ""),
	rule(`\b(?:financial services,|financial (?:firms?|organi[sz]ations?))|金融業界`, "金融分野の組織", ""),
	rule(`\b(?:higher education|educational institutions?)\b|教育機関`, "教育機関", ""),
	rule(`\b(?:target(?:ed|ing)?|compromised|affected|impacted) (?:multiple |several |different )?organi[sz]ations?\b|被害組織`, "被害・標的組織（名称不明）", ""),
	rule(`\b(?:infected|enrolled|compromised) .{0,48}(?:set.top boxes|consumer devices)\b`, "被害端末（所有者不明）", ""),
	rule(`\b(?:U\.?S\.?[- ]based|American) organi[sz]ation|米国の組織`, "米国の組織", ""),
	rule(`financial institution|financial services (?:company|organization)|金融機関`, "金融機関", ""),
	rule(`government agenc(?:y|ies)|政府機関`, "政府機関", ""),
	rule(`healthcare organi[sz]ation|hospital[s]?\b|医療機関|病院`, "医療機関", ""),
	rule(`university|universities|大学`, "大学", ""),
	rule(`Japanese (?:company|organization)|国内企業|日本企業`, "国内企業", ""),
}

type block struct {
	heading string
	lines   []string
}

func splitBlocks(text string) []block {
	var out []block
	var intro []string
	for _, line := range strings.Split(text, "\n") {
		line = cleanText(line)
		if line == "" {
			continue
		}
		if len(line) <= 210 && endHead.MatchString(line) {
			break
		}
		if len(line) <= 210 && sectionHead.MatchString(line) {
			if len(out) >= 8 {
				break
			}
			out = append(out, block{heading: truncate(line, 130)})
		} else if len(out) > 0 {
			out[len(out)-1].lines = append(out[len(out)-1].lines, line)
		} else {
			intro = append(intro, line)
		}
	}
	if len(out) == 0 {
		return []block{{heading: "Article", lines: intro}}
	}
	return out
}
func around(line string, i int) string {
	from := max(0, i-95)
	for from > 0 && !utf8.RuneStart(line[from]) {
		from--
	}
	return truncate(line[from:], 420)
}

// A hit keeps its own source sentence, even when two statements are joined.
type hit struct{ label, alias, quote string }
type observation struct {
	actor, cap, infra, victim hit
	signal, ambiguous         bool
}
type selection struct {
	best   observation
	score  int
	signal bool
	lead   hit
}

func detect(sentence string, rules []detectionRule) hit {
	for _, r := range rules {
		if m := r.phrase.FindStringIndex(sentence); m != nil {
			return hit{r.label, r.alias, around(sentence, m[0])}
		}
	}
	return hit{}
}
func identify(s string) (hit, bool) {
	var out hit
	if !strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return out, false
	}
	// Ignore parenthesized aliases as extra actors; preserve original evidence.
	clean := former.ReplaceAllStringFunc(s, func(v string) string { return strings.Repeat(" ", len(v)) })
	for _, pat := range []*regexp.Regexp{numberedActor, actorName, actorLabel, actorBefore} {
		for _, m := range pat.FindAllStringSubmatchIndex(clean, 10) {
			if len(m) > 2 {
				m = m[2:]
			}
			name := clean[m[0]:m[1]]
			if slices.Contains([]string{"Group", "This", "The", "Google", "Mandiant", "Microsoft", "GTIG", "Team", "Unknown", "UNC", "APT", "Russia", "China"}, name) {
				continue
			}
			if out.label != "" && name != out.label {
				return hit{}, true
			}
			out = hit{name, "", around(s, m[0])}
		}
	}
	return out, false
}
func extractSentence(s string) observation {
	o := observation{}
	exploitation := activeUse.FindStringIndex(s)
	o.signal = exploitation != nil || incidentSignal.MatchString(s)
	o.actor, o.ambiguous = identify(s)
	o.cap = detect(s, capabilityRules)
	if o.cap.label == "" && exploitation != nil {
		o.cap = hit{"脆弱性の悪用（試行を含む）", "", around(s, exploitation[0])}
	}
	o.infra = detect(s, infraRules)
	o.victim = detect(s, victimRules)
	return o
}
func (x *selection) consider(o observation, span int) {
	if !o.signal {
		return
	}
	x.signal = true
	if o.cap.label == "" {
		return
	}
	if x.lead.label == "" {
		x.lead = o.cap
	}
	if o.ambiguous && span > 1 {
		return
	}
	// Prefer multiple independent vertices and then the shortest evidence span.
	score := 0
	if o.actor.label != "" {
		score += 12
	}
	if o.victim.label != "" {
		score += 11
	}
	if o.infra.label != "" {
		score += 10
	}
	if score == 0 {
		return
	}
	score -= span
	if score > x.score {
		x.score = score
		x.best = o
	}
}
func combine(a, b observation) observation {
	o := a
	o.signal = a.signal || b.signal
	o.ambiguous = a.ambiguous || b.ambiguous || a.actor.label != "" && b.actor.label != "" && a.actor.label != b.actor.label
	if o.ambiguous {
		o.actor = hit{}
	}
	if o.actor.label == "" && !o.ambiguous {
		o.actor = b.actor
	}
	if o.cap.label == "" || o.cap.label == "なりすまし" && (b.cap.label == "フィッシング" || b.cap.label == "アプリ経由のフィッシング") {
		o.cap = b.cap
	}
	if o.infra.label == "" {
		o.infra = b.infra
	}
	if o.victim.label == "" {
		o.victim = b.victim
	}
	return o
}

var sentenceBoundary = regexp.MustCompile(`[。！？]|[.?!]["”’]?\s+`)
var continued = regexp.MustCompile(`(?i)^(?:spanning .{0,72}, these (?:intrusions|attacks|incidents)|this|these|that|those|it|they|the (?:affected organi[sz]ations?|attacker|threat actor|actor|group|campaign|victim|attack|intrusion|incident)|we (?:also )?(?:observed|identified) evidence|(?:google threat intelligence group .{0,10} )?tracks? this activity)\b|^(?:この|その|同(?:組織|攻撃|社)|当該|これら|本(?:件|事案|攻撃))`)

// Advisory tables, aggregate statistics, and references to the KEV list
// are not statements about a particular observed attack.
var backgroundOnly = regexp.MustCompile(`(?i)known exploited vulnerabilities|proportion of|exploitation (?:rates?|statistics|trends)|(?:percentage|count|number|share|fraction|majority) of (?:all |the )?(?:disclosed |known |actively |exploited )*vulnerabilit|[0-9]% of (?:all )?(?:disclosed )?vulnerabilit|悪用(?:率|状況の統計)|脆弱性の(?:割合|件数)`)
var contrast = regexp.MustCompile(`(?i)^(?:rather than |instead of |unlike )[^,]{1,180},\s+`)
var boundaryNoise = regexp.MustCompile(`(?i)^(?:https?://|written by:|(?:figure|table|図|表)\s*\d|[\\{<])`)

func evaluateBlock(b block) selection {
	var result selection
	var scope observation
	numbered := b.heading != "Article"
	var sections []observation
	for _, line := range b.lines {
		if len(line) < 8 || len(line) > 8192 || boundaryNoise.MatchString(line) {
			continue
		}
		var previous observation
		var paragraph observation
		for _, s := range sentenceBoundary.Split(line, -1) {
			s = contrast.ReplaceAllString(strings.TrimSpace(s), "")
			if len(s) < 6 || len(s) > 1800 || negative.MatchString(s) || backgroundOnly.MatchString(s) {
				previous = observation{}
				continue
			}
			current := extractSentence(s)
			result.consider(current, 1)
			// For unnumbered reports only join neighboring sentences with a
			// reference back to the previous sentence, never separate paragraphs.
			if continued.MatchString(s) && (previous.signal || current.signal) {
				joined := combine(previous, current)
				if previous.infra.label == "メッセージアプリ" && current.cap.label == "フィッシング" {
					joined.cap = hit{"アプリ経由のフィッシング", "Spearphishing via Service", current.cap.quote}
					current.cap = joined.cap
				}
				result.consider(joined, 2)
			}
			previous = current
			if numbered {
				paragraph = combine(paragraph, current)
			}
		}
		if numbered {
			sections = append(sections, paragraph)
			scope = combine(scope, paragraph)
		}
	}
	// A numbered case is an explicit scope. Do not extend this exception
	// across competing named actors or indefinitely into later paragraphs.
	if numbered && !scope.ambiguous {
		for i := range sections {
			var window observation
			for j := i; j < min(i+7, len(sections)); j++ {
				window = combine(window, sections[j])
				result.consider(window, 3+j-i)
			}
		}
	}
	return result
}

type referenceHit struct {
	ID                    int64
	Provider, Title, Term string
}
type draftResult struct {
	Screening, Lead, LeadExcerpt string
	Doc                          Case
	Terms                        []string
	Matches                      []referenceHit
}
type articleResult struct {
	draftResult
	Status, Fetched, Digest, Body, Rules string
	Exists                               bool
}

func derive(doc int64, d intelDoc, digest string) draftResult {
	c := Case{ID: fmt.Sprintf("RSS-%d", doc), Title: truncate(d.Title, 220), Status: "draft", Notes: "ルールで抽出した未確認の候補。本文・出典と照合してから判断してください。記事の公開日時を事象の発生日時に流用していません。"}
	terms := articleTerms(d.body)
	provenance := fmt.Sprintf("doc/%d · body SHA-256 %s · %s", doc, digest, rulesVersion)
	var screen selection
	for _, b := range splitBlocks(d.body) {
		picked := evaluateBlock(b)
		screen.signal = screen.signal || picked.signal
		if screen.lead.label == "" {
			screen.lead = picked.lead
		}
		if picked.score == 0 {
			continue
		}
		o := picked.best
		actor, proof := o.actor.label, o.actor.quote
		cap, tech, capProof := o.cap.label, o.cap.alias, o.cap.quote
		infra, infraProof := o.infra.label, o.infra.quote
		victim, victimProof := o.victim.label, o.victim.quote
		idx := len(c.Events) + 1
		event := Event{ID: fmt.Sprintf("E%02d", idx), Name: truncate(b.heading+" · "+cap, 140), Phase: "Unclassified", Description: "本文の同じ節で検出した候補です。関連性・帰属・日時は要確認。"}
		for i, x := range []struct {
			feature                     *Feature
			kind, label, alias, excerpt string
		}{
			{&event.Adversary, "threat-actor", actor, "", proof},
			{&event.Capability, "attack-pattern", cap, tech, capProof},
			{&event.Infrastructure, "infrastructure", infra, "", infraProof},
			{&event.Victim, "victim", victim, "", victimProof},
		} {
			f := x.feature
			f.Kind = "unknown"
			if x.label == "" {
				continue
			}
			key := fmt.Sprintf("%s-%d", event.ID, i)
			ev := "src-" + key
			name := x.label
			if x.kind == "victim" && b.heading != "Article" {
				name += fmt.Sprintf(" · 事例%d", idx)
			}
			ent := Entity{ID: key, Kind: x.kind, Name: name, Notes: "未確認の抽出候補"}
			if x.alias != "" {
				ent.Aliases = []string{x.alias}
				terms = append(terms, norm(x.alias))
			}
			if x.kind == "threat-actor" {
				terms = append(terms, norm(name))
				// Only consider aliases adjacent to this actor's exact name.
				for _, m := range aliasList.FindAllStringSubmatchIndex(d.body, 32) {
					if !strings.Contains(d.body[max(0, m[0]-len(name)-6):m[0]], name) {
						continue
					}
					for _, s := range regexp.MustCompile(`, | and |、`).Split(d.body[m[2]:m[3]], 4) {
						if len(s) >= 3 && len(s) < 36 {
							terms = append(terms, norm(s))
						}
					}
				}
			}
			// Reuse an identical named actor. Generic channels, targets and capabilities
			// are kept per section; equal types are not proof of a common resource.
			if i == 0 {
				for _, prior := range c.Entities {
					if prior.Kind == x.kind && prior.Name == name {
						ent.ID = prior.ID
						break
					}
				}
			}
			if ent.ID == key {
				c.Entities = append(c.Entities, ent)
			}
			c.Evidence = append(c.Evidence, Evidence{ID: ev, Title: b.heading + " · " + x.kind, Source: d.Source + " · " + d.URL, Date: d.Published, Excerpt: x.excerpt, Provenance: provenance})
			f.Kind = "hypothesis"
			f.Reason = "本文の語句に基づく候補。ルール " + rulesVersion
			f.Entities = []string{ent.ID}
			f.Evidence = []string{ev}
		}
		c.Events = append(c.Events, event)
	}
	slices.Sort(terms)
	draft := draftResult{Doc: c, Terms: slices.Compact(terms), Matches: []referenceHit{}}
	switch {
	case len(c.Events) > 0:
		draft.Screening = "draft"
	case screen.lead.label != "":
		draft.Screening = "partial"
		draft.Lead = screen.lead.label
		draft.LeadExcerpt = screen.lead.quote
	case screen.signal:
		draft.Screening = "no_method"
	default:
		draft.Screening = "no_signal"
	}
	return draft
}

func referenceMatches(tx *sql.Tx, a *draftResult) error {
	if len(a.Terms) == 0 {
		return nil
	}
	terms, _ := json.Marshal(a.Terms)
	rows, e := tx.Query(`SELECT d.id,d.provider,json_extract(d.data,'$.Title'),min(t.term)
 FROM intel_terms t JOIN json_each(?) j ON t.term=j.value JOIN intel_docs d ON d.id=t.doc
 WHERE d.provider IN ('attack','epss','kev') AND
 (lower(json_extract(d.data,'$.Title')) LIKE t.term||' · %' OR
 (d.provider='attack' AND instr(' '||lower(json_extract(d.data,'$.Title')),' · '||t.term)>0)
 OR (d.provider='attack' AND json_extract(d.data,'$.Summary') LIKE 'intrusion-set %' AND t.term NOT GLOB 't[0-9]*'))
 AND NOT EXISTS(SELECT 1 FROM intel_docs v WHERE v.provider=d.provider AND v.origin=d.origin AND v.id>d.id)
 GROUP BY d.id ORDER BY d.id DESC LIMIT 80`, string(terms))
	if e != nil {
		return e
	}
	defer rows.Close()
	a.Matches = []referenceHit{}
	for rows.Next() {
		var v referenceHit
		if e = rows.Scan(&v.ID, &v.Provider, &v.Title, &v.Term); e != nil {
			return e
		}
		a.Matches = append(a.Matches, v)
	}
	return rows.Err()
}

// Refresh one unpromoted derived draft at a time. Do the CPU work without
// holding the single SQLite connection. A promotion racing this job wins.
// Changing a draft must never change article evidence or a human case.
func (l *lab) refreshDrafts() error {
	ctx := l.feedCtx
	var last int64
	for {
		var raw []byte
		var body, digest string
		e := l.db.QueryRowContext(ctx, `SELECT a.doc,d.data,a.body,a.digest FROM intel_articles a JOIN intel_docs d ON d.id=a.doc
   WHERE a.doc>? AND a.rules='diamond-1' AND a.digest<>'' AND NOT EXISTS(SELECT 1 FROM revisions r WHERE r.id='RSS-'||a.doc)
   ORDER BY a.doc LIMIT 1`, last).Scan(&last, &raw, &body, &digest)
		if e == sql.ErrNoRows {
			return nil
		}
		if e != nil {
			return e
		}
		if hashBytes([]byte(body)) != digest {
			return fmt.Errorf("digest mismatch for article %d", last)
		}
		var d intelDoc
		if e = json.Unmarshal(raw, &d); e != nil {
			return e
		}
		d.body = body
		draft := derive(last, d, digest)
		if e = draft.Doc.validate(); e != nil {
			return e
		}
		tx, e := l.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		e = replaceDraft(tx, last, digest, draft)
		if e != nil {
			tx.Rollback()
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
	}
}
func replaceDraft(tx *sql.Tx, id int64, digest string, draft draftResult) error {
	if e := referenceMatches(tx, &draft); e != nil {
		return e
	}
	b, e := json.Marshal(draft)
	if e != nil {
		return e
	}
	_, e = tx.Exec(`UPDATE intel_articles SET draft=?,rules=? WHERE doc=? AND digest=? AND rules='diamond-1'
  AND NOT EXISTS(SELECT 1 FROM revisions r WHERE r.id='RSS-'||intel_articles.doc)`, string(b), rulesVersion, id, digest)
	return e
}

func saveArticle(tx *sql.Tx, id int64, d intelDoc, when string) error {
	var digest string
	var draft draftResult
	if d.body != "" {
		digest = hashBytes([]byte(d.body))
		draft = derive(id, d, digest)
		if e := draft.Doc.validate(); e != nil {
			return e
		}
		if e := referenceMatches(tx, &draft); e != nil {
			return e
		}
	}
	b, e := json.Marshal(draft)
	if e != nil {
		return e
	}
	_, e = tx.Exec(`INSERT INTO intel_articles(doc,body,digest,fetched,status,draft,rules) VALUES(?,?,?,?,?,?,?)
 ON CONFLICT(doc) DO UPDATE SET body=excluded.body,digest=excluded.digest,fetched=excluded.fetched,status=excluded.status,draft=excluded.draft,rules=excluded.rules WHERE intel_articles.digest=''`, id, d.body, digest, when, d.bodyStatus, string(b), rulesVersion)
	return e
}

func (l *lab) article(w http.ResponseWriter, r *http.Request) {
	n, e := strconv.ParseInt(r.PathValue("doc"), 10, 64)
	if e != nil || n < 1 {
		fail(w, 400, "invalid document")
		return
	}
	tx, e := l.db.BeginTx(r.Context(), nil)
	if e != nil {
		internal(w, e)
		return
	}
	defer tx.Rollback()
	var a articleResult
	var b []byte
	e = tx.QueryRow(`SELECT body,digest,fetched,status,draft,rules,EXISTS(SELECT 1 FROM revisions WHERE id='RSS-'||intel_articles.doc) FROM intel_articles WHERE doc=?`, n).Scan(&a.Body, &a.Digest, &a.Fetched, &a.Status, &b, &a.Rules, &a.Exists)
	if e == sql.ErrNoRows && r.Method != "POST" {
		send(w, 200, articleResult{Status: "pending"})
		return
	}
	if e == sql.ErrNoRows {
		fail(w, 404, "article unavailable")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	if e = json.Unmarshal(b, &a.draftResult); e != nil {
		internal(w, e)
		return
	}
	if e = referenceMatches(tx, &a.draftResult); e != nil {
		internal(w, e)
		return
	}
	if r.Method != "POST" {
		send(w, 200, a)
		return
	}
	var v struct{ Digest, Rules string }
	if !input(w, r, &v) {
		return
	}
	if a.Exists || v.Rules != "" && v.Rules != a.Rules || len(a.Doc.Events) == 0 || v.Digest != a.Digest || a.Digest == "" {
		fail(w, 409, "作成済み、変更済み、または事象候補がありません。")
		return
	}
	actor := l.auth.identity(r)
	if actor.Role != "admin" && actor.Role != "analyst" {
		fail(w, 403, "write denied")
		return
	}
	if e = a.Doc.validate(); e != nil {
		fail(w, 422, "invalid draft")
		return
	}
	data, e := json.Marshal(a.Doc)
	if e != nil {
		internal(w, e)
		return
	}
	if _, e = tx.Exec("INSERT INTO revisions(id,rev,actor,doc) VALUES(?,1,?,?)", a.Doc.ID, actor.ID, string(data)); e != nil {
		internal(w, e)
		return
	}
	if e = onCaseSaved(tx, a.Doc, 1); e != nil {
		internal(w, e)
		return
	}
	if _, e = tx.Exec(auditInsert, actor.ID, "intel.draft", a.Doc.ID, "doc/"+r.PathValue("doc")); e != nil {
		internal(w, e)
		return
	}
	if e = tx.Commit(); e != nil {
		internal(w, e)
		return
	}
	send(w, 201, map[string]string{"ID": a.Doc.ID})
}
