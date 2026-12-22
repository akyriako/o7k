package openstack

import (
	"context"
	"fmt"
	"strings"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack"
	"golang.org/x/mod/semver"

	magnumversions "github.com/gophercloud/gophercloud/v2/openstack/containerinfra/apiversions"
	manilaversions "github.com/gophercloud/gophercloud/v2/openstack/sharedfilesystems/apiversions"
)

type clientServiceBuilder func(*gophercloud.ProviderClient, gophercloud.EndpointOpts) (*gophercloud.ServiceClient, error)

func (c *Context) getClientService(key string, opts gophercloud.EndpointOpts, builder clientServiceBuilder) (*gophercloud.ServiceClient, error) {
	if c.Provider == nil {
		return nil, fmt.Errorf("context %q is not connected", c.Cloud)
	}

	if client, ok := c.serviceClients.Load(key); ok {
		return client.(*gophercloud.ServiceClient), nil
	}

	client, err := builder(c.Provider, opts)
	if err != nil {
		return nil, fmt.Errorf("creating %s client: %w", key, err)
	}

	actual, _ := c.serviceClients.LoadOrStore(key, client)
	return actual.(*gophercloud.ServiceClient), nil
}

type apiVersion struct {
	ID         string
	MinVersion string
	Version    string
}

func getAPIVersions(ctx context.Context, client *gophercloud.ServiceClient) ([]apiVersion, error) {
	var versions []apiVersion

	switch client.Type {
	case "container-infrastructure-management":
		pages, err := magnumversions.List(client).AllPages(ctx)
		if err != nil {
			return nil, err
		}

		items, err := magnumversions.ExtractAPIVersions(pages)
		if err != nil {
			return nil, err
		}

		for _, v := range items {
			versions = append(versions, apiVersion{
				ID:         v.ID,
				MinVersion: v.MinVersion,
				Version:    v.Version,
			})
		}

	case "shared-file-system":
		pages, err := manilaversions.List(client).AllPages(ctx)
		if err != nil {
			return nil, err
		}

		items, err := manilaversions.ExtractAPIVersions(pages)
		if err != nil {
			return nil, err
		}

		for _, v := range items {
			versions = append(versions, apiVersion{
				ID:         v.ID,
				MinVersion: v.MinVersion,
				Version:    v.Version,
			})
		}

	default:
		return nil, fmt.Errorf("API version discovery unsupported for service %q", client.Type)
	}

	return versions, nil
}

func checkMicroversion(ctx context.Context, client *gophercloud.ServiceClient, minimum, required string) error {
	versions, err := getAPIVersions(ctx, client)
	if err != nil {
		return err
	}

	for _, v := range versions {
		if semver.Compare(minimum, v.ID) != 0 {
			continue
		}

		version := strings.TrimSpace(v.Version)
		if version != "" && !strings.HasPrefix(version, "v") {
			version = "v" + version
		}

		if !semver.IsValid(version) {
			version = v.ID
		}

		if semver.Compare(required, version) <= 0 {
			return nil
		}
	}

	return fmt.Errorf("requested microversion %s is unsupported", required)
}

func (c *Context) IdentityV3() (*gophercloud.ServiceClient, error) {
	return c.getClientService("identity", gophercloud.EndpointOpts{}, openstack.NewIdentityV3)
}

func (c *Context) ComputeV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("compute", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewComputeV2)
}

func (c *Context) NetworkV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("network", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewNetworkV2)
}

func (c *Context) ImageV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("image", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewImageV2)
}

func (c *Context) BlockStorageV3() (*gophercloud.ServiceClient, error) {
	return c.getClientService("block-storage", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewBlockStorageV3)
}

func (c *Context) OrchestrationV1() (*gophercloud.ServiceClient, error) {
	return c.getClientService("orchestration", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewOrchestrationV1)
}

func (c *Context) DNSV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("dns", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewDNSV2)
}

func (c *Context) LoadBalancerV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("load-balancer", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewLoadBalancerV2)
}

func (c *Context) KeyManagerV1() (*gophercloud.ServiceClient, error) {
	return c.getClientService("key-manager", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewKeyManagerV1)
}

func (c *Context) ObjectStorageV1() (*gophercloud.ServiceClient, error) {
	return c.getClientService("object-storage", gophercloud.EndpointOpts{Region: c.Region}, openstack.NewObjectStorageV1)
}

func (c *Context) SharedFileSystemV2() (*gophercloud.ServiceClient, error) {
	return c.getClientService("shared-file-system", gophercloud.EndpointOpts{Region: c.Region}, newSharedFileSystemV2)
}

func newSharedFileSystemV2(provider *gophercloud.ProviderClient, opts gophercloud.EndpointOpts) (*gophercloud.ServiceClient, error) {
	client, err := openstack.NewSharedFileSystemV2(provider, opts)
	if err != nil {
		return nil, err
	}

	minimum := "v2.0"
	required := "v2.60"

	err = checkMicroversion(context.Background(), client, minimum, required)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Context) ContainerInfraV1() (*gophercloud.ServiceClient, error) {
	return c.getClientService(
		"container-infra",
		gophercloud.EndpointOpts{Region: c.Region},
		newContainerInfraV1,
	)
}

func newContainerInfraV1(provider *gophercloud.ProviderClient, opts gophercloud.EndpointOpts) (*gophercloud.ServiceClient, error) {
	client, err := openstack.NewContainerInfraV1(provider, opts)
	if err != nil {
		return nil, err
	}

	minimum := "v1"
	required := "v1.10"

	err = checkMicroversion(context.Background(), client, minimum, required)
	if err != nil {
		return nil, err
	}

	client.Microversion = strings.TrimLeft(required, "v")
	return client, nil
}

func (c *Context) DBV1() (*gophercloud.ServiceClient, error) {
	return c.getClientService(
		"database",
		gophercloud.EndpointOpts{Region: c.Region},
		openstack.NewDBV1,
	)
}
