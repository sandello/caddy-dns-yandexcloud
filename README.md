# Yandex Cloud DNS module for Caddy

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with Yandex Cloud DNS.

## Caddy module name

```text
dns.providers.yandexcloud
```

## Building

Build Caddy with this module using [xcaddy](https://github.com/caddyserver/xcaddy):

```sh
xcaddy build --with github.com/sandello/caddy-dns-yandexcloud
```

## Configuration

With an IAM token:

```caddyfile
tls {
	dns yandexcloud {
		iam_token {env.YC_IAM_TOKEN}
		folder_id {env.YC_FOLDER_ID}
	}
}
```

With the service account attached to a Yandex Cloud Compute instance:

```caddyfile
tls {
	dns yandexcloud {
		use_instance_service_account
	}
}
```

The equivalent JSON configuration for IAM token authentication:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "yandexcloud",
				"iam_token": "{env.YC_IAM_TOKEN}",
				"folder_id": "{env.YC_FOLDER_ID}"
			}
		}
	}
}
```

For instance service account authentication:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "yandexcloud",
				"use_instance_service_account": true
			}
		}
	}
}
```

Configure exactly one authentication method: either `iam_token` or `use_instance_service_account`. When using `iam_token`, `folder_id` is required. When using `use_instance_service_account`, `folder_id` is optional and defaults to the instance metadata folder ID.
