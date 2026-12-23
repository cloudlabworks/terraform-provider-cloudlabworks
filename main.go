package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	ds "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var version = "dev"
var endpoint = "https://api.cloudlabworks.dev"
var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

type clw struct{}

func (clw) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName, r.Version = "cloudlabworks", version
}
func (clw) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse)          {}
func (clw) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {}
func (clw) Resources(context.Context) []func() resource.Resource                              { return nil }
func (clw) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{func() datasource.DataSource { return permissions{} }}
}

type permissions struct{}
type lookupModel struct {
	Cloud          types.String `tfsdk:"cloud"`
	Role           types.String `tfsdk:"role"`
	Actor          types.String `tfsdk:"actor"`
	Origin         types.String `tfsdk:"origin"`
	SourceURL      types.String `tfsdk:"source_url"`
	DocLastUpdated types.String `tfsdk:"doc_last_updated"`
	FetchedAt      types.String `tfsdk:"fetched_at"`
	Count          types.Int64  `tfsdk:"permission_count"`
	Lists          types.Map    `tfsdk:"lists"`
	NotesJSON      types.String `tfsdk:"notes_json"`
}
type result struct {
	Cloud, Role, Actor, Origin string
	Source                     struct {
		URL            string `json:"url"`
		DocLastUpdated string `json:"doc_last_updated"`
		Fetched        string `json:"fetched"`
	}
	Lists map[string][]string
	Count *int64
	Notes json.RawMessage
}

func (permissions) Metadata(_ context.Context, q datasource.MetadataRequest, r *datasource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_nc2_permissions"
}
func (permissions) Schema(_ context.Context, _ datasource.SchemaRequest, r *datasource.SchemaResponse) {
	r.Schema = ds.Schema{Description: "Read public NC2 onboarding permissions and provenance from CloudLab Works.", Attributes: map[string]ds.Attribute{
		"cloud":            ds.StringAttribute{Required: true, Description: "aws, azure, or gcp."},
		"role":             ds.StringAttribute{Required: true, Description: "AWS onboarding-user, Azure nc2-app, or GCP console-sa or nodes-sa."},
		"actor":            ds.StringAttribute{Computed: true},
		"origin":           ds.StringAttribute{Computed: true},
		"source_url":       ds.StringAttribute{Computed: true},
		"doc_last_updated": ds.StringAttribute{Computed: true},
		"fetched_at":       ds.StringAttribute{Computed: true},
		"permission_count": ds.Int64Attribute{Computed: true},
		"lists":            ds.MapAttribute{Computed: true, ElementType: types.ListType{ElemType: types.StringType}},
		"notes_json":       ds.StringAttribute{Computed: true},
	}}
}

func fetch(ctx context.Context, api string, c *http.Client, cloud, role string) (result, error) {
	var data result
	switch cloud + "/" + role {
	case "aws/onboarding-user", "azure/nc2-app", "gcp/console-sa", "gcp/nodes-sa":
	default:
		return data, fmt.Errorf("unsupported cloud and role: %q / %q", cloud, role)
	}
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/v1/nc2/permissions/"+cloud+"/"+role, nil)
	if err != nil {
		return data, err
	}
	q.Header.Set("Accept", "application/json")
	q.Header.Set("User-Agent", "terraform-provider-cloudlabworks/"+version)
	resp, err := c.Do(q)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("CloudLab Works API returned HTTP %d", resp.StatusCode)
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return data, err
	}
	if len(body) > limit {
		return data, fmt.Errorf("API response exceeded %d bytes", limit)
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return data, err
	}
	if data.Cloud != cloud || data.Role != role || data.Source.URL == "" || data.Source.Fetched == "" || data.Count == nil || *data.Count < 0 || data.Lists == nil {
		return data, fmt.Errorf("API response is missing expected fields or does not match the requested cloud and role")
	}
	return data, nil
}
func (permissions) Read(ctx context.Context, q datasource.ReadRequest, r *datasource.ReadResponse) {
	var m lookupModel
	r.Diagnostics.Append(q.Config.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	d, err := fetch(ctx, endpoint, client, m.Cloud.ValueString(), m.Role.ValueString())
	if err != nil {
		r.Diagnostics.AddError("CloudLab Works permissions lookup failed", err.Error())
		return
	}
	m.Actor = types.StringValue(d.Actor)
	m.Origin = types.StringValue(d.Origin)
	m.SourceURL = types.StringValue(d.Source.URL)
	m.DocLastUpdated = types.StringValue(d.Source.DocLastUpdated)
	m.FetchedAt = types.StringValue(d.Source.Fetched)
	m.Count = types.Int64Value(*d.Count)
	m.NotesJSON = types.StringValue(string(d.Notes))
	lists := map[string][]string{}
	for key, values := range d.Lists {
		if values == nil {
			values = []string{}
		}
		lists[key] = values
	}
	var diag = r.Diagnostics
	m.Lists, diag = types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, lists)
	r.Diagnostics.Append(diag...)
	if !r.Diagnostics.HasError() {
		r.Diagnostics.Append(r.State.Set(ctx, &m)...)
	}
}
func main() {
	err := providerserver.Serve(context.Background(), func() provider.Provider { return clw{} }, providerserver.ServeOpts{
		Address: "registry.terraform.io/cloudlabworks/cloudlabworks",
	})
	if err != nil {
		log.Fatal(err)
	}
}
