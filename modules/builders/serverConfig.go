package builders

import (
	"errors"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var (
	ErrLocationRequired = errors.New("location is required")
	ErrNetworkRequired  = errors.New("must provide a private network or enable public ip")
)

type ServerCreateBuilder struct {
	opts hcloud.ServerCreateOpts
}

func NewServerCreateBuilder() *ServerCreateBuilder {
	return &ServerCreateBuilder{
		opts: hcloud.ServerCreateOpts{
			StartAfterCreate: new(true),
			Automount:        new(true),
			PublicNet: &hcloud.ServerCreatePublicNet{
				EnableIPv4: false,
				EnableIPv6: false,
			},
		},
	}
}

// Build validates and returns the server creation options.
// The builder must not be reused after a successful Build.
func (b *ServerCreateBuilder) Build() (*hcloud.ServerCreateOpts, error) {
	err := b.opts.Validate()
	if err != nil {
		return nil, err
	}

	if b.opts.Location == nil || (b.opts.Location.Name == "" && b.opts.Location.ID == 0) {
		return nil, ErrLocationRequired
	}

	if !b.opts.PublicNet.EnableIPv4 && !b.opts.PublicNet.EnableIPv6 && !(b.opts.Networks != nil && b.opts.Networks[0].ID != 0) {
		return nil, ErrNetworkRequired
	}
	return &b.opts, nil
}

func (b *ServerCreateBuilder) Name(name string) *ServerCreateBuilder {
	b.opts.Name = name
	return b
}
func (b *ServerCreateBuilder) ServerType(serverType string) *ServerCreateBuilder {
	b.opts.ServerType = &hcloud.ServerType{Name: serverType}
	return b
}
func (b *ServerCreateBuilder) Image(imageID int64) *ServerCreateBuilder {
	b.opts.Image = &hcloud.Image{ID: imageID}
	return b
}
func (b *ServerCreateBuilder) AddSSHKeys(keyIDs ...int64) *ServerCreateBuilder {
	for _, id := range keyIDs {
		b.opts.SSHKeys = append(b.opts.SSHKeys, &hcloud.SSHKey{
			ID: id,
		})
	}
	return b
}
func (b *ServerCreateBuilder) Location(locationName string) *ServerCreateBuilder {
	b.opts.Location = &hcloud.Location{Name: locationName}
	return b
}
func (b *ServerCreateBuilder) UserData(data string) *ServerCreateBuilder {
	b.opts.UserData = data
	return b
}
func (b *ServerCreateBuilder) StartAfterCreate(enabled bool) *ServerCreateBuilder {
	b.opts.StartAfterCreate = hcloud.Ptr(enabled)
	return b
}
func (b *ServerCreateBuilder) Labels(labels map[string]string) *ServerCreateBuilder {
	b.opts.Labels = labels
	return b
}

func (b *ServerCreateBuilder) Automount(enabled bool) *ServerCreateBuilder {
	b.opts.Automount = hcloud.Ptr(enabled)
	return b
}

func (b *ServerCreateBuilder) AddVolumes(volumesIDs ...int64) *ServerCreateBuilder {
	for _, id := range volumesIDs {
		b.opts.Volumes = append(b.opts.Volumes, &hcloud.Volume{
			ID: id,
		})
	}
	return b
}
func (b *ServerCreateBuilder) AddNetworks(networksIDs ...int64) *ServerCreateBuilder {
	for _, id := range networksIDs {
		b.opts.Networks = append(b.opts.Networks, &hcloud.Network{
			ID: id,
		})
	}
	return b
}
func (b *ServerCreateBuilder) AddFirewalls(firewallsIDs ...int64) *ServerCreateBuilder {
	for _, id := range firewallsIDs {
		b.opts.Firewalls = append(b.opts.Firewalls, &hcloud.ServerCreateFirewall{
			Firewall: hcloud.Firewall{ID: id},
		})
	}
	return b
}
func (b *ServerCreateBuilder) EnableIPv4(enabled bool) *ServerCreateBuilder {
	b.opts.PublicNet.EnableIPv4 = enabled
	return b
}
func (b *ServerCreateBuilder) EnableIPv6(enabled bool) *ServerCreateBuilder {
	b.opts.PublicNet.EnableIPv6 = enabled
	return b
}
func (b *ServerCreateBuilder) LocationID(id int64) *ServerCreateBuilder {
	b.opts.Location = &hcloud.Location{ID: id}
	return b
}
