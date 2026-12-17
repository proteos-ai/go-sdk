// Package registry provides the registry-service API at /registry/v1: the
// module registry customers see as the Marketplace. Publishers own listings
// (`publisher/slug`); each listing has immutable releases with an outline.
//
//	r := registry.New(client)
//	result, err := r.Publish(ctx, "proteos", "tasks", request, sourceArchive)
//	detail, err := r.GetListing(ctx, "proteos", "tasks")
//
// registry-service returns bare single objects; lists wrap in {meta, data}.
package registry

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	registrymodel "go.proteos.ai/model/registry"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/internal/httpx"
)

const basePath = "/registry/v1"

// Client calls registry-service.
type Client struct{ c *sdk.Client }

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client { return &Client{c: c} }

// ListListingsOptions filters ListListings. Search matches slug, name and
// description, or the key, name and summary of an item in the latest
// release; Kind keeps listings whose latest release has an item of that
// kind. With either set, each listing carries its MatchedItems.
type ListListingsOptions struct {
	Publisher string `json:"publisher,omitempty"`
	Search    string `json:"search,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Page      int    `json:"page,omitempty"`
	PageSize  int    `json:"page_size,omitempty"`
}

func (r *Client) CreatePublisher(ctx context.Context, request registrymodel.CreatePublisherRequest) (registrymodel.Publisher, error) {
	var out registrymodel.Publisher
	err := r.c.Do(ctx, http.MethodPost, basePath+"/publishers", request, &out)
	return out, err
}

func (r *Client) GetPublisher(ctx context.Context, key string) (registrymodel.Publisher, error) {
	var out registrymodel.Publisher
	err := r.c.Do(ctx, http.MethodGet, basePath+"/publishers/"+url.PathEscape(key), nil, &out)
	return out, err
}

func (r *Client) ListListings(ctx context.Context, opts *ListListingsOptions) (sdk.ListResult[registrymodel.Listing], error) {
	var out sdk.ListResult[registrymodel.Listing]
	err := r.c.DoWithQuery(ctx, http.MethodGet, basePath+"/listings", opts, nil, &out)
	return out, err
}

func (r *Client) GetListing(ctx context.Context, publisher string, slug string) (registrymodel.ListingDetail, error) {
	var out registrymodel.ListingDetail
	err := r.c.Do(ctx, http.MethodGet, listingPath(publisher, slug), nil, &out)
	return out, err
}

func (r *Client) GetRelease(ctx context.Context, publisher string, slug string, version string) (registrymodel.Release, error) {
	var out registrymodel.Release
	err := r.c.Do(ctx, http.MethodGet, listingPath(publisher, slug)+"/releases/"+url.PathEscape(version), nil, &out)
	return out, err
}

// Publish uploads a release: the metadata plus the source archive (tar.gz of
// the module folder). Publishing identical source under an existing version
// returns that release with IsCreated false.
func (r *Client) Publish(ctx context.Context, publisher string, slug string, request registrymodel.PublishReleaseRequest, source []byte) (registrymodel.PublishReleaseResult, error) {
	var out registrymodel.PublishReleaseResult
	metadata, err := json.Marshal(request)
	if err != nil {
		return out, err
	}
	err = r.c.DoMultipart(ctx, http.MethodPost, listingPath(publisher, slug)+"/releases",
		map[string]string{"metadata": string(metadata)},
		httpx.MultipartFile{
			FieldName:   "source",
			Filename:    slug + "-" + request.Version + ".tar.gz",
			ContentType: "application/gzip",
			Reader:      bytes.NewReader(source),
		},
		&out,
	)
	return out, err
}

// DownloadSource streams a release's source archive; only members of the
// publisher org may read it. The caller MUST Close the body.
func (r *Client) DownloadSource(ctx context.Context, publisher string, slug string, version string) (io.ReadCloser, error) {
	body, _, err := r.c.DoRaw(ctx, http.MethodGet, listingPath(publisher, slug)+"/releases/"+url.PathEscape(version)+"/source", nil)
	return body, err
}

func listingPath(publisher string, slug string) string {
	return basePath + "/listings/" + url.PathEscape(publisher) + "/" + url.PathEscape(slug)
}
