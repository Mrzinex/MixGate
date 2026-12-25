package subserver

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"strings"
)

type launchApp struct {
	Name     string
	Note     string
	Download template.URL
	Import   template.URL
}

type osView struct {
	Key   string
	Label string
	Apps  []launchApp
}

func importURL(app, subURL, name, confHref string) template.URL {
	enc := url.QueryEscape(subURL)
	switch strings.ToLower(app) {
	case "v2rayng":
		return template.URL("v2rayng://install-config?url=" + enc + "#" + name)
	case "streisand":
		return template.URL("streisand://import/" + subURL)
	case "hiddify":
		return template.URL("hiddify://import/" + subURL + "#" + name)
	case "happ":
		return template.URL("happ://add/" + subURL)
	case "v2box":
		return template.URL("v2box://install-sub?url=" + enc + "&name=" + name)
	case "clash verge", "clash":
		return template.URL("clash://install-config?url=" + enc)
	case "wireguard", "amneziawg":
		if confHref != "" && !strings.HasPrefix(confHref, "#") {
			return template.URL(confHref)
		}
	}
	return ""
}

func buildLaunchers(subURL, name, confHref string) []osView {
	hub := DownloadHub()
	out := make([]osView, 0, len(hub))
	for _, os := range hub {
		v := osView{Key: os.Key, Label: os.Label}
		for _, a := range os.Apps {
			v.Apps = append(v.Apps, launchApp{
				Name:     a.Name,
				Note:     a.Note,
				Download: a.URL,
				Import:   importURL(a.Name, subURL, name, confHref),
			})
		}
		out = append(out, v)
	}
	return out
}

func transportLabel(t string) string {
	switch strings.ToLower(t) {
	case "ws":
		return "WS"
	case "grpc":
		return "gRPC"
	case "h2", "http":
		return "H2"
	case "httpupgrade":
		return "HTTPUpgrade"
	case "xhttp", "splithttp":
		return "XHTTP"
	case "kcp", "mkcp":
		return "mKCP"
	case "quic":
		return "QUIC"
	default:
		return strings.ToUpper(t)
	}
}

func protoBadge(kind, uri string) string {
	uri = strings.TrimSpace(uri)
	switch kind {
	case "vless", "trojan":
		name := "VLESS"
		if kind == "trojan" {
			name = "Trojan"
		}
		u, err := url.Parse(uri)
		if err != nil {
			return name
		}
		q := u.Query()
		sec := strings.ToLower(q.Get("security"))
		typ := strings.ToLower(q.Get("type"))
		switch {
		case sec == "reality":
			return name + " · Reality"
		case typ != "" && typ != "tcp" && typ != "raw":
			return name + " · " + transportLabel(typ)
		case sec == "tls" && kind == "vless":
			return name + " · TLS"
		}
		return name
	case "vmess":
		raw := strings.TrimPrefix(uri, "vmess://")
		if i := strings.IndexAny(raw, "#?"); i >= 0 {
			raw = raw[:i]
		}
		var dec []byte
		var err error
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if dec, err = enc.DecodeString(raw); err == nil {
				break
			}
		}
		if err != nil {
			return "VMess"
		}
		var m map[string]any
		if json.Unmarshal(dec, &m) != nil {
			return "VMess"
		}
		net := strings.ToLower(fmt.Sprint(m["net"]))
		if net != "" && net != "tcp" && net != "<nil>" {
			return "VMess · " + transportLabel(net)
		}
		if tls := strings.ToLower(fmt.Sprint(m["tls"])); tls == "tls" {
			return "VMess · TLS"
		}
		return "VMess"
	case "shadowsocks", "ss":
		return "Shadowsocks"
	case "hy2", "hysteria2":
		return "Hysteria2"
	case "hysteria":
		return "Hysteria"
	case "tuic":
		return "TUIC"
	}
	return ""
}

func wgEndpoint(content string) string {
	for _, line := range strings.Split(content, "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(l), "endpoint") {
			if i := strings.Index(l, "="); i >= 0 {
				return strings.TrimSpace(l[i+1:])
			}
		}
	}
	return ""
}