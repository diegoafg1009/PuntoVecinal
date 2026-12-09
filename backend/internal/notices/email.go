package notices

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/mailer"
)

// statusLabels are the Spanish names of the report statuses.
var statusLabels = map[string]string{
	"publicado":   "Publicado",
	"derivado":    "Derivado",
	"recibido":    "Recibido por la entidad",
	"en_atencion": "En atención",
	"atendido":    "Atendido según la entidad",
	"cerrado":     "Cerrado",
}

// noticeText is what a notice says, in Spanish, for Avisos-like surfaces.
func noticeText(kind string, count int, status, authorName string) string {
	switch kind {
	case KindAporte:
		if authorName != "" {
			return "Nuevo aporte de " + authorName
		}
		return "Nuevo aporte"
	case KindStatus:
		return "Ahora está " + statusLabels[status]
	case KindComments:
		if count == 1 {
			return "1 comentario nuevo"
		}
		return fmt.Sprintf("%d comentarios nuevos", count)
	case KindSupport:
		return fmt.Sprintf("Ahora a %d vecinos les afecta", count)
	default:
		return "Reporte nuevo cerca"
	}
}

var emailHTML = template.Must(template.New("email").Parse(`<!doctype html>
<html lang="es"><body style="font-family:sans-serif">
<h2>{{.Title}}</h2>
<ul>{{range .Lines}}<li>{{.}}</li>{{end}}</ul>
<p><a href="{{.ReportURL}}">Ver el reporte</a></p>
<p style="color:#666;font-size:12px"><a href="{{.UnsubscribeURL}}">Dejar de recibir estos correos</a></p>
</body></html>`))

// buildEmail renders one email for the items waiting for a neighbor on a
// report. All items must belong to the same group.
func buildEmail(items []QueuedEmail, appURL, apiURL string, secret []byte) mailer.Message {
	first := items[0]
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = noticeText(it.Kind, 1, it.Status, it.AuthorName)
	}
	token := UnsubscribeToken(secret, first.UserID)
	reportURL := strings.TrimRight(appURL, "/") + "/reports/" + first.ReportID.String()
	unsubURL := strings.TrimRight(appURL, "/") + "/unsubscribe?token=" + url.QueryEscape(token)
	oneClick := strings.TrimRight(apiURL, "/") + "/email/unsubscribe?token=" + url.QueryEscape(token)

	var buf bytes.Buffer
	_ = emailHTML.Execute(&buf, map[string]any{
		"Title": first.ReportTitle, "Lines": lines, "ReportURL": reportURL, "UnsubscribeURL": unsubURL,
	})
	text := first.ReportTitle + "\n\n- " + strings.Join(lines, "\n- ") +
		"\n\nVer el reporte: " + reportURL + "\n\nDejar de recibir estos correos: " + unsubURL + "\n"
	return mailer.Message{
		To:      first.Email,
		Subject: fmt.Sprintf("Novedades de \"%s\"", first.ReportTitle),
		Text:    text,
		HTML:    buf.String(),
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + oneClick + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	}
}
