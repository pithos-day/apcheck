package render

import (
	"bytes"
	"encoding/json"
	"html"
	"io"
	"strings"
	"text/template"

	"github.com/pithos-day/apcheck/internal/tracker"
)

// WaybarOutput は Waybar の custom モジュールに return-type: json で渡す値。
type WaybarOutput struct {
	Text       string   `json:"text"`
	Tooltip    string   `json:"tooltip"`
	Class      []string `json:"class"`
	Percentage int      `json:"percentage"`
	// Alt は Waybar の format-icons で {icon} を選ぶキー。full / near-full / normal / error のどれか。
	Alt string `json:"alt"`
}

// WaybarTemplates は設定ファイルの waybar.text と waybar.tooltip。
type WaybarTemplates struct {
	Text, Tooltip string
}

// Waybar は s を Waybar 用の値にする。テンプレートが壊れていても、エラーを表示する値を返す。
func Waybar(s tracker.Snapshot, t WaybarTemplates, nearFullRatio float64) WaybarOutput {
	v := NewView(s, nearFullRatio)
	// Waybar は text と tooltip を Pango マークアップとして解釈するので、外から来た文字列はエスケープする。
	v.Error = html.EscapeString(v.Error)
	for i := range v.Games {
		v.Games[i].Name = html.EscapeString(v.Games[i].Name)
	}

	out := WaybarOutput{Class: waybarClasses(s, v), Alt: waybarAlt(s, v)}
	for _, g := range v.Games {
		out.Percentage = max(out.Percentage, g.Percent)
	}

	text, err := executeTemplate("text", t.Text, v)
	if err != nil {
		return WaybarError("template error", err.Error())
	}
	tooltip, err := executeTemplate("tooltip", t.Tooltip, v)
	if err != nil {
		return WaybarError("template error", err.Error())
	}
	out.Text, out.Tooltip = strings.TrimSpace(text), strings.TrimSpace(tooltip)
	if !s.Usable() {
		// 一度も取得できていないときは、テンプレートの代わりに原因を出す。
		out.Text = "AP --"
		if v.Error != "" {
			out.Tooltip = v.Error
		}
	}
	return out
}

// WaybarError は設定の読み込みに失敗したときなど、Snapshot を作れないときの表示。
func WaybarError(text, detail string) WaybarOutput {
	return WaybarOutput{Text: "AP " + text, Tooltip: html.EscapeString(detail), Class: []string{"error"}, Alt: "error"}
}

// waybarAlt は全ゲームをまとめた状態を 1 つ返す。取得の失敗はキャッシュで表示できる限り alt には出さず、class の stale で表す。
func waybarAlt(s tracker.Snapshot, v View) string {
	if !s.Usable() {
		return "error"
	}
	alt := "normal"
	for _, g := range v.Games {
		switch {
		case g.Full:
			return "full"
		case g.NearFull:
			alt = "near-full"
		}
	}
	return alt
}

func waybarClasses(s tracker.Snapshot, v View) []string {
	var classes []string
	full, near := false, false
	for _, g := range v.Games {
		full = full || g.Full
		near = near || g.NearFull
	}
	switch {
	case full:
		classes = append(classes, "full")
	case near:
		classes = append(classes, "near-full")
	}
	// ゲームごとの状態。CSS で「スターレイルだけ満タン」のように区別できるようにする。
	for _, g := range v.Games {
		switch {
		case g.Full:
			classes = append(classes, g.Key+"-full")
		case g.NearFull:
			classes = append(classes, g.Key+"-near-full")
		}
	}
	switch {
	case s.AuthError:
		classes = append(classes, "auth-error")
	case !s.Usable():
		classes = append(classes, "error")
	case s.Stale:
		classes = append(classes, "stale")
	}
	if classes == nil {
		classes = []string{}
	}
	return classes
}

func executeTemplate(name, text string, v View) (string, error) {
	tmpl, err := template.New(name).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := tmpl.Execute(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

// WriteWaybar は out を 1 行の JSON で書く。
func WriteWaybar(w io.Writer, out WaybarOutput) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}
