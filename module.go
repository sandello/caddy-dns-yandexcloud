package yandexcloud

import (
	"errors"
	"strconv"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	yc "github.com/sandello/libdns-yandexcloud"
)

// Provider lets Caddy read and manipulate DNS records hosted by Yandex Cloud DNS.
type Provider struct{ *yc.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.yandexcloud",
		New: func() caddy.Module { return &Provider{new(yc.Provider)} },
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
func (p *Provider) Provision(_ caddy.Context) error {
	repl := caddy.NewReplacer()
	p.IAMToken = repl.ReplaceAll(p.IAMToken, "")
	p.FolderID = repl.ReplaceAll(p.FolderID, "")

	if p.IAMToken == "" && !p.UseInstanceServiceAccount {
		return errors.New("missing Yandex Cloud authentication: set iam_token or use_instance_service_account")
	}
	if p.IAMToken != "" && p.UseInstanceServiceAccount {
		return errors.New("Yandex Cloud authentication methods are mutually exclusive: set iam_token or use_instance_service_account")
	}
	if p.IAMToken != "" && p.FolderID == "" {
		return errors.New("folder_id is required when iam_token is set")
	}
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			return d.Err("inline arguments are not supported; use a block")
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "iam_token":
				if !d.AllArgs(&p.IAMToken) {
					return d.ArgErr()
				}
			case "folder_id":
				if !d.AllArgs(&p.FolderID) {
					return d.ArgErr()
				}
			case "use_instance_service_account":
				value := "true"
				if d.NextArg() {
					value = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
				useInstanceServiceAccount, err := strconv.ParseBool(value)
				if err != nil {
					return d.Errf("invalid use_instance_service_account value: %v", err)
				}
				p.UseInstanceServiceAccount = useInstanceServiceAccount
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	return nil
}

var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
