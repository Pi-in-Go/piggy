package signin

import (
	"encoding/json"
	"github.com/MichaelKinsy/PiG/chord/next/host"
	chordhttp "github.com/MichaelKinsy/PiG/chord/nextnode/http"
	"github.com/Pi-in-Go/piggy/internal/base"
	"strings"
)

const linkStylesheetCSS = `/* The page's UI font as the page sets it (src/web/page.css): Inter, served by the base, over the brand's serif. */
:root { --semantic-font-family-ui: "Inter Variable", var(--primitive-font-family-sans-serif); }
body {
	margin: 0;
	min-block-size: 100dvh;
	display: grid;
	place-items: center;
	background: var(--semantic-color-background-canvas);
	color: var(--semantic-color-text-primary);
	font: var(--semantic-typography-ui-primary);
}
main {
	box-sizing: border-box;
	inline-size: min(100%, var(--semantic-dimension-size-max-width-modal));
	padding: var(--semantic-dimension-space-gap-large);
}
form { display: flex; flex-direction: column; gap: var(--semantic-dimension-space-gap-small); }
[hidden] { display: none !important; }
label { font: var(--semantic-typography-ui-label); }
.hint { margin: 0; font: var(--semantic-typography-ui-secondary); color: var(--semantic-color-text-secondary); }
input, button {
	box-sizing: border-box;
	min-block-size: var(--semantic-dimension-size-x-large);
	border-radius: var(--semantic-dimension-radius-small);
	font: var(--semantic-typography-ui-primary);
	padding-inline: var(--semantic-dimension-space-control-padding-inline-small);
}
input {
	inline-size: 100%;
	background: var(--semantic-color-background-fill-secondary);
	border: var(--semantic-dimension-border-width-default) solid var(--semantic-color-border-edge);
	color: var(--semantic-color-text-primary);
}
button {
	margin-block-start: var(--semantic-dimension-space-gap-small);
	border: 0;
	box-shadow: inset 0 0 0 var(--semantic-dimension-border-width-default) var(--semantic-color-border-edge);
	background: var(--semantic-color-background-fill-primary);
	color: var(--semantic-color-text-on-primary-fill);
	cursor: pointer;
}
button:hover:not(:disabled) { background: var(--semantic-color-background-fill-primary-hover); }
button:disabled { cursor: not-allowed; opacity: var(--semantic-number-opacity-disabled); }
`

// LinkPage renders the owner link redemption HTML page with CSP nonce.
// Upstream: apps/p4/plugins/sign-in/link-page.ts:21-29.
func LinkPage(path, nonce string) string {
	storageJSON, _ := json.Marshal(base.SignInStorage)
	linkUsedJSON, _ := json.Marshal(EnglishMessages[MsgLinkUsed])
	script := append(preludeScript(path),
		"const done = (answer) => { if (answer?.token) localStorage.setItem("+string(storageJSON)+", answer.token);",
		"  if (answer?.open) location.replace(answer.open);",
		"  else status.textContent = "+string(linkUsedJSON)+"; };",
		"if (!token) { status.textContent = 'Sign in with a one-time owner link from the server (run: piggy owner-link).'; }",
		"else { post({ token }).then(done); }",
	)
	return renderLinkPage(nonce, "<p id=status>"+EnglishMessages[MsgSigningIn]+"</p>", script)
}

// InviteLinkPage renders the invite link redemption HTML page with CSP nonce.
// Upstream: apps/p4/plugins/sign-in/link-page.ts:37-65.
func InviteLinkPage(path, nonce string) string {
	storageJSON, _ := json.Marshal(base.SignInStorage)
	refusalsJSON, _ := json.Marshal(map[string]string{
		"invalid":   EnglishMessages[MsgRefusedInvalid],
		"expired":   EnglishMessages[MsgRefusedExpired],
		"gone":      EnglishMessages[MsgRefusedGone],
		"inviter":   EnglishMessages[MsgRefusedInviter],
		"guestsOut": EnglishMessages[MsgRefusedGuestsOut],
		"groupGone": EnglishMessages[MsgRefusedGroupGone],
	})
	linkFailedJSON, _ := json.Marshal(EnglishMessages[MsgLinkFailed])
	body := strings.Join([]string{
		"<p id=status>" + EnglishMessages[MsgSigningIn] + "</p>",
		"<form id=join hidden>",
		"<label for=name>" + EnglishMessages[MsgYourName] + "</label>",
		"<input id=name name=name required maxlength=200 autocomplete=name>",
		"<p class=hint>" + EnglishMessages[MsgYourNameHint] + "</p>",
		"<button type=submit>" + EnglishMessages[MsgJoin] + "</button>",
		"</form>",
	}, "\n")
	script := append(preludeScript(path),
		"const kept = localStorage.getItem("+string(storageJSON)+");",
		"if (kept) headers.authorization = 'Bearer ' + kept;",
		"const form = document.getElementById('join');",
		"const name = document.getElementById('name');",
		"const done = (answer) => { if (answer?.token) localStorage.setItem("+string(storageJSON)+", answer.token);",
		"  if (answer?.open) { location.replace(answer.open); return; }",
		"  if (answer?.ask) { status.hidden = true; form.hidden = false; name.value = answer.ask.note; name.focus();",
		"    form.querySelector('button').disabled = false; return; }",
		"  const refusals = "+string(refusalsJSON)+";",
		"  form.hidden = true; status.hidden = false;",
		"  status.textContent = refusals[answer?.refused] ?? "+string(linkFailedJSON)+"; };",
		"form.addEventListener('submit', (event) => { event.preventDefault();",
		"  const typed = name.value.trim(); if (typed === '') return;",
		"  form.querySelector('button').disabled = true; post({ token, name: typed }).then(done); });",
		"post({ token }).then(done);",
	)
	return renderLinkPage(nonce, body, script)
}

func preludeScript(path string) []string {
	pathJSON, _ := json.Marshal(path)
	return []string{
		"const token = location.hash.slice(1); history.replaceState(null, '', location.pathname);",
		"const status = document.getElementById('status');",
		"const headers = { 'content-type': 'application/json' };",
		"const post = (body) => fetch(" + string(pathJSON) + ", { method: 'POST', headers, body: JSON.stringify(body) })",
		"  .then((r) => r.ok || r.status === 403 ? r.json().catch(() => undefined) : undefined, () => undefined);",
	}
}

func renderLinkPage(nonce, body string, script []string) string {
	lines := []string{
		"<!doctype html>",
		`<html lang="en">`,
		`<meta charset="utf-8">`,
		`<meta name="viewport" content="width=device-width, initial-scale=1">`,
		"<title>Pi</title>",
		`<link rel="stylesheet" href="/fonts/inter/index.css">`,
		`<link rel="stylesheet" href="/tokens.css">`,
		`<link rel="stylesheet" href="link.css">`,
		"<main>" + body + "</main>",
		`<script nonce="` + nonce + `">`,
	}
	lines = append(lines, script...)
	lines = append(lines, "</script>")
	return strings.Join(lines, "\n")
}

// LinkStylesheetResponse returns the link.css Chord HttpResponse.
func LinkStylesheetResponse() chordhttp.HttpResponse {
	data := []byte(linkStylesheetCSS)
	size := int64(len(data))
	return chordhttp.HttpResponse{
		Kind:   chordhttp.KindBytes,
		Mime:   "text/css; charset=utf-8",
		Size:   &size,
		Inline: true,
		Headers: []chordhttp.ResponseHeader{
			chordhttp.HeaderOf("Cache-Control", "public, max-age=86400"),
		},
		Read: func(offset int64, length int, _ host.Ctx) ([]byte, error) {
			if offset >= int64(len(data)) {
				return nil, nil
			}
			end := offset + int64(length)
			if end > int64(len(data)) {
				end = int64(len(data))
			}
			return data[offset:end], nil
		},
	}
}

// LinkAnswer returns the JSON response for a redeemed owner/invite link.
func LinkAnswer(open, token string) chordhttp.HttpResponse {
	val := map[string]any{"open": open}
	if token != "" {
		val["token"] = token
	}
	return chordhttp.HttpResponse{
		Kind:  chordhttp.KindJSON,
		Value: val,
	}
}
