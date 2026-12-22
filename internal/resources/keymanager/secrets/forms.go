package secrets

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	barbicansecrets "github.com/gophercloud/gophercloud/v2/openstack/keymanager/v1/secrets"
)

func (r *Resource) create() tea.Cmd {
	return func() tea.Msg {
		return resource.FormMsg{
			Form: resource.Form{
				ID:          "create",
				Title:       "Create Barbican Secret",
				Description: "",
				Fields: []resource.FormField{
					{
						Key:   "name",
						Title: "Name",
						Type:  resource.FormFieldInput,
					},
					{
						Key:    "secret_type",
						Title:  "Secret Type",
						Type:   resource.FormFieldSelect,
						Values: []string{"opaque"},
						Options: []resource.FormOption{
							{Label: "Opaque", Value: "opaque"},
							{Label: "Symmetric", Value: "symmetric"},
							{Label: "Public", Value: "public"},
							{Label: "Private", Value: "private"},
							{Label: "Passphrase", Value: "passphrase"},
							{Label: "Certificate", Value: "certificate"},
						},
					},
					{
						Key:    "payload_content_type",
						Title:  "Content Type",
						Type:   resource.FormFieldSelect,
						Values: []string{"text/plain"},
						Options: []resource.FormOption{
							{Label: "Plain Text", Value: "text/plain"},
							{Label: "Binary", Value: "application/octet-stream"},
						},
					},
					{
						Key:    "payload_content_encoding",
						Title:  "Content Encoding",
						Type:   resource.FormFieldSelect,
						Values: []string{""},
						Options: []resource.FormOption{
							{Label: "None", Value: ""},
							{Label: "Base64", Value: "base64"},
						},
					},
					{
						Key:   "payload",
						Title: "Payload",
						Type:  resource.FormFieldText,
					},
				},
			},
		}
	}
}

func (r *Resource) Submit(ctx context.Context, formID string, values resource.FormValues) tea.Cmd {
	return func() tea.Msg {
		switch formID {
		case "create":
			return r.submitCreate(ctx, values)

		default:
			return resource.ErrorMsg{
				Err: fmt.Errorf("unsupported form %q", formID),
			}
		}
	}
}

func (r *Resource) submitCreate(ctx context.Context, values resource.FormValues) tea.Msg {
	opts := barbicansecrets.CreateOpts{
		Name:                   values.GetString("name"),
		SecretType:             barbicansecrets.SecretType(values.GetString("secret_type")),
		Payload:                values.GetString("payload"),
		PayloadContentType:     values.GetString("payload_content_type"),
		PayloadContentEncoding: values.GetString("payload_content_encoding"),
	}

	if opts.Payload == "" {
		return resource.ErrorMsg{
			Err: fmt.Errorf("secret payload must not be empty"),
		}
	}

	if opts.PayloadContentType == "application/octet-stream" &&
		opts.PayloadContentEncoding != "base64" {
		return resource.ErrorMsg{
			Err: fmt.Errorf("binary payload requires base64 encoding"),
		}
	}

	if opts.PayloadContentEncoding == "base64" {
		if _, err := base64.StdEncoding.DecodeString(opts.Payload); err != nil {
			return resource.ErrorMsg{
				Err: fmt.Errorf("invalid base64 payload"),
			}
		}
	}

	client, err := r.context.KeyManagerV1()
	if err != nil {
		return resource.ErrorMsg{Err: err}
	}

	result := barbicansecrets.Create(
		ctx,
		client,
		opts,
	)

	if result.Err != nil {
		return resource.ErrorMsg{
			Err: fmt.Errorf("creating secret failed"),
		}
	}

	return resource.CommandCompletedMsg{
		RefreshOnCompletion: true,
	}
}
