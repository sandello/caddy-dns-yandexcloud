package yandexcloud

import (
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	yc "github.com/sandello/libdns-yandexcloud"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		token    string
		folderID string
		instance bool
	}{
		{
			name: "iam token",
			input: `yandexcloud {
				iam_token token
				folder_id folder
			}`,
			token:    "token",
			folderID: "folder",
		},
		{
			name: "instance service account",
			input: `yandexcloud {
				use_instance_service_account
			}`,
			instance: true,
		},
		{
			name: "instance service account false",
			input: `yandexcloud {
				use_instance_service_account false
			}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := newProvider(yc.Provider{})
			if err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(test.input)); err != nil {
				t.Fatalf("UnmarshalCaddyfile failed: %v", err)
			}
			if p.IAMToken != test.token || p.FolderID != test.folderID || p.UseInstanceServiceAccount != test.instance {
				t.Fatalf("provider = {IAMToken:%q FolderID:%q UseInstanceServiceAccount:%t}", p.IAMToken, p.FolderID, p.UseInstanceServiceAccount)
			}
		})
	}
}

func TestUnmarshalCaddyfileRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "positional argument",
			input: "yandexcloud token",
			want:  "inline arguments are not supported",
		},
		{
			name: "unknown directive",
			input: `yandexcloud {
				api_token token
			}`,
			want: "unrecognized subdirective",
		},
		{
			name: "missing iam token",
			input: `yandexcloud {
				iam_token
			}`,
			want: "wrong argument count",
		},
		{
			name: "missing folder id",
			input: `yandexcloud {
				folder_id
			}`,
			want: "wrong argument count",
		},
		{
			name: "invalid bool",
			input: `yandexcloud {
				use_instance_service_account maybe
			}`,
			want: "invalid use_instance_service_account value",
		},
		{
			name: "too many bool args",
			input: `yandexcloud {
				use_instance_service_account true false
			}`,
			want: "wrong argument count",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := newProvider(yc.Provider{}).UnmarshalCaddyfile(caddyfile.NewTestDispenser(test.input))
			checkErr(t, err, test.want)
		})
	}
}

func TestProvisionValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  yc.Provider
		wantErr string
	}{
		{
			name:    "missing auth",
			wantErr: "missing Yandex Cloud authentication",
		},
		{
			name: "conflicting auth",
			config: yc.Provider{
				IAMToken:                  "token",
				FolderID:                  "folder",
				UseInstanceServiceAccount: true,
			},
			wantErr: "mutually exclusive",
		},
		{
			name:    "missing folder id with iam token",
			config:  yc.Provider{IAMToken: "token"},
			wantErr: "folder_id is required",
		},
		{
			name:   "iam token",
			config: yc.Provider{IAMToken: "token", FolderID: "folder"},
		},
		{
			name:   "instance service account",
			config: yc.Provider{UseInstanceServiceAccount: true},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := newProvider(test.config).Provision(caddy.Context{})
			checkErr(t, err, test.wantErr)
		})
	}
}

func TestProvisionReplacesPlaceholders(t *testing.T) {
	t.Setenv("YC_TEST_IAM_TOKEN", "token")
	t.Setenv("YC_TEST_FOLDER_ID", "folder")

	p := newProvider(yc.Provider{
		IAMToken: "{env.YC_TEST_IAM_TOKEN}",
		FolderID: "{env.YC_TEST_FOLDER_ID}",
	})

	if err := p.Provision(caddy.Context{}); err != nil {
		t.Fatalf("Provision failed: %v", err)
	}
	if p.IAMToken != "token" || p.FolderID != "folder" {
		t.Fatalf("provider = {IAMToken:%q FolderID:%q}", p.IAMToken, p.FolderID)
	}
}

func newProvider(config yc.Provider) *Provider {
	return &Provider{Provider: &config}
}

func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("got error %q, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("got nil error, want substring %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want substring %q", err, want)
	}
}
