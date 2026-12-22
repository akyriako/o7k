package recordsets

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	dnsrecordsets "github.com/gophercloud/gophercloud/v2/openstack/dns/v2/recordsets"
	dnszones "github.com/gophercloud/gophercloud/v2/openstack/dns/v2/zones"
)

func (r *Resource) create(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.DNSV2()
		if err != nil {
			return resource.ErrorMsg{Err: err}
		}

		pages, err := dnszones.List(
			client,
			dnszones.ListOpts{},
		).AllPages(context.Background())
		if err != nil {
			return resource.ErrorMsg{
				Err: fmt.Errorf("listing DNS zones: %w", err),
			}
		}

		zones, err := dnszones.ExtractZones(pages)
		if err != nil {
			return resource.ErrorMsg{
				Err: fmt.Errorf("extracting DNS zones: %w", err),
			}
		}

		options := make([]resource.FormOption, 0, len(zones))

		zoneID := row.Fields["zone_id"]

		for _, zone := range zones {
			if zoneID != "" && zone.ID != zoneID {
				continue
			}

			options = append(options, resource.FormOption{
				Label: zone.Name,
				Value: zone.ID,
			})
		}

		if len(options) == 0 {
			return resource.ErrorMsg{
				Err: fmt.Errorf("no DNS zones available"),
			}
		}

		zoneField := resource.FormField{
			Key:     "zone_id",
			Title:   "Zone",
			Type:    resource.FormFieldSelect,
			Values:  []string{options[0].Value},
			Options: options,
		}

		description := ""

		if zoneID != "" {
			zoneField = resource.FormField{
				Key:    "zone_id",
				Type:   resource.FormFieldHidden,
				Values: []string{zoneID},
			}

			description = "Zone: " + options[0].Label
		}

		return resource.FormMsg{
			Form: resource.Form{
				ID:          "create",
				Title:       "Create DNS Recordset",
				Description: description,
				Fields: []resource.FormField{
					zoneField,
					{
						Key:         "name",
						Title:       "Name",
						Description: "Relative DNS name (@ for zone apex)",
						Type:        resource.FormFieldInput,
					},
					{
						Key:    "type",
						Title:  "Type",
						Type:   resource.FormFieldSelect,
						Values: []string{"A"},
						Options: []resource.FormOption{
							{Label: "A", Value: "A"},
							{Label: "AAAA", Value: "AAAA"},
							{Label: "CNAME", Value: "CNAME"},
							{Label: "MX", Value: "MX"},
							{Label: "TXT", Value: "TXT"},
							{Label: "SRV", Value: "SRV"},
							{Label: "PTR", Value: "PTR"},
							{Label: "NS", Value: "NS"},
							{Label: "CAA", Value: "CAA"},
							{Label: "NAPTR", Value: "NAPTR"},
							{Label: "SSHFP", Value: "SSHFP"},
						},
					},
					{
						Key:         "ttl",
						Title:       "TTL",
						Description: "Leave empty to inherit zone TTL",
						Type:        resource.FormFieldInput,
					},
					{
						Key:   "description",
						Title: "Description",
						Type:  resource.FormFieldInput,
					},
					{
						Key:         "records",
						Title:       "Records",
						Description: "One record per line",
						Type:        resource.FormFieldList,
					},
				},
			},
		}
	}
}

func (r *Resource) edit(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.DNSV2()
		if err != nil {
			return resource.ErrorMsg{Err: err}
		}

		zoneID := row.Fields["zone_id"]

		recordset, err := dnsrecordsets.Get(
			context.Background(),
			client,
			zoneID,
			row.ID,
		).Extract()

		if err != nil {
			return resource.ErrorMsg{
				Err: fmt.Errorf("getting DNS recordset %q: %w", row.ID, err),
			}
		}

		ttl := ""
		if recordset.TTL > 0 {
			ttl = strconv.Itoa(recordset.TTL)
		}

		return resource.FormMsg{
			Form: resource.Form{
				ID:          "edit",
				Title:       "Edit DNS Recordset",
				Description: recordset.Name + " (" + recordset.Type + ")",
				Fields: []resource.FormField{
					{
						Key:    "zone_id",
						Type:   resource.FormFieldHidden,
						Values: []string{zoneID},
					},
					{
						Key:    "recordset_id",
						Type:   resource.FormFieldHidden,
						Values: []string{recordset.ID},
					},
					{
						Key:         "ttl",
						Title:       "TTL",
						Description: "Leave empty to keep current TTL",
						Type:        resource.FormFieldInput,
						Values:      []string{ttl},
					},
					{
						Key:    "description",
						Title:  "Description",
						Type:   resource.FormFieldInput,
						Values: []string{recordset.Description},
					},
					{
						Key:         "records",
						Title:       "Records",
						Description: "One record per line",
						Type:        resource.FormFieldList,
						Values:      recordset.Records,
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
		case "edit":
			return r.submitEdit(ctx, values)
		default:
			return resource.ErrorMsg{
				Err: fmt.Errorf("unsupported form %q", formID),
			}
		}
	}
}

func (r *Resource) submitCreate(ctx context.Context, values resource.FormValues) tea.Msg {
	zoneID := values.GetString("zone_id")

	opts := dnsrecordsets.CreateOpts{
		Name:        strings.TrimSpace(values.GetString("name")),
		Type:        values.GetString("type"),
		Description: values.GetString("description"),
	}

	if zoneID == "" {
		return resource.ErrorMsg{
			Err: fmt.Errorf("DNS zone must be selected"),
		}
	}

	if opts.Name == "" {
		return resource.ErrorMsg{
			Err: fmt.Errorf("recordset name must not be empty"),
		}
	}

	for _, record := range values["records"] {
		if record = strings.TrimSpace(record); record != "" {
			opts.Records = append(opts.Records, record)
		}
	}

	if len(opts.Records) == 0 {
		return resource.ErrorMsg{
			Err: fmt.Errorf("at least one DNS record is required"),
		}
	}

	if value := strings.TrimSpace(values.GetString("ttl")); value != "" {
		ttl, err := strconv.Atoi(value)
		if err != nil || ttl <= 0 {
			return resource.ErrorMsg{
				Err: fmt.Errorf("TTL must be a positive integer"),
			}
		}

		opts.TTL = ttl
	}

	client, err := r.context.DNSV2()
	if err != nil {
		return resource.ErrorMsg{Err: err}
	}

	zone, err := dnszones.Get(
		ctx,
		client,
		zoneID,
	).Extract()

	if err != nil {
		return resource.ErrorMsg{
			Err: fmt.Errorf("getting DNS zone %q: %w", zoneID, err),
		}
	}

	zoneName := strings.TrimSuffix(zone.Name, ".")

	if opts.Name == "@" {
		opts.Name = zoneName + "."
	} else {
		opts.Name = strings.TrimSuffix(opts.Name, ".") +
			"." + zoneName + "."
	}

	_, err = dnsrecordsets.Create(
		ctx,
		client,
		zoneID,
		opts,
	).Extract()

	if err != nil {
		return resource.ErrorMsg{
			Err: fmt.Errorf("creating DNS recordset %q: %w", opts.Name, err),
		}
	}

	return resource.CommandCompletedMsg{
		RefreshOnCompletion: true,
	}
}

func (r *Resource) submitEdit(ctx context.Context, values resource.FormValues) tea.Msg {
	zoneID := values.GetString("zone_id")
	recordsetID := values.GetString("recordset_id")

	if zoneID == "" || recordsetID == "" {
		return resource.ErrorMsg{
			Err: fmt.Errorf("missing DNS zone or recordset ID"),
		}
	}

	description := values.GetString("description")

	opts := dnsrecordsets.UpdateOpts{
		Description: &description,
	}

	for _, record := range values["records"] {
		if record = strings.TrimSpace(record); record != "" {
			opts.Records = append(opts.Records, record)
		}
	}

	if len(opts.Records) == 0 {
		return resource.ErrorMsg{
			Err: fmt.Errorf("at least one DNS record is required"),
		}
	}

	if value := strings.TrimSpace(values.GetString("ttl")); value != "" {
		ttl, err := strconv.Atoi(value)
		if err != nil || ttl <= 0 {
			return resource.ErrorMsg{
				Err: fmt.Errorf("TTL must be a positive integer"),
			}
		}

		opts.TTL = &ttl
	}

	client, err := r.context.DNSV2()
	if err != nil {
		return resource.ErrorMsg{Err: err}
	}

	_, err = dnsrecordsets.Update(
		ctx,
		client,
		zoneID,
		recordsetID,
		opts,
	).Extract()

	if err != nil {
		return resource.ErrorMsg{
			Err: fmt.Errorf("updating DNS recordset %q: %w", recordsetID, err),
		}
	}

	return resource.CommandCompletedMsg{
		RefreshOnCompletion: true,
	}
}
