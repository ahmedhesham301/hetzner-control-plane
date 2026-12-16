package builders

import (
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/stretchr/testify/require"
)

func TestNewServerCreateBuilder(t *testing.T) {
	want := &ServerCreateBuilder{opts: *defaultOpts()}

	require.Equal(t, want, NewServerCreateBuilder())
}

func TestServerCreateBuilder_Build(t *testing.T) {
	tests := []struct {
		name   string
		modify func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts)
	}{
		{
			name: "all required fields",
		},
		{
			name: "disable start after create",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.StartAfterCreate(false)
				want.StartAfterCreate = new(false)
			},
		},
		{
			name: "disable automount",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.Automount(false)
				want.Automount = new(false)
			},
		},
		{
			name: "add ssh key",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.AddSSHKeys(1234)
				want.SSHKeys = []*hcloud.SSHKey{{ID: 1234}}
			},
		},
		{
			name: "add firewalls",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.AddFirewalls(1234)
				want.Firewalls = []*hcloud.ServerCreateFirewall{
					{Firewall: hcloud.Firewall{ID: 1234}},
				}
			},
		},
		{
			name: "add volumes",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.AddVolumes(1234)
				want.Volumes = []*hcloud.Volume{{ID: 1234}}
			},
		},
		{
			name: "add networks",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.AddNetworks(1234)
				want.Networks = []*hcloud.Network{{ID: 1234}}
			},
		},
		{
			name: "add userdata",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.UserData("the user data")
				want.UserData = "the user data"
			},
		},
		{
			name: "labels",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.Labels(map[string]string{"foo": "bar"})
				want.Labels = map[string]string{"foo": "bar"}
			},
		},
		{
			name: "location id",
			modify: func(b *ServerCreateBuilder, want *hcloud.ServerCreateOpts) {
				b.LocationID(2)
				want.Location = &hcloud.Location{ID: 2}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := validBuilder()
			want := validOpts()

			if tt.modify != nil {
				tt.modify(b, want)
			}

			got, err := b.Build()

			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestServerCreateBuilder_Build_Validation(t *testing.T) {
	tests := []struct {
		name    string
		builder *ServerCreateBuilder
		wantErr error
	}{
		{
			name:    "missing all fields",
			builder: NewServerCreateBuilder(),
			wantErr: hcloud.ArgumentError("missing field [Name] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing name",
			builder: validBuilder().Name(""),
			wantErr: hcloud.ArgumentError("missing field [Name] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing server type",
			builder: NewServerCreateBuilder().Name("server-1").Image(123).Location("nbg1").EnableIPv4(true),
			wantErr: hcloud.ArgumentError("missing field [ServerType] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing image",
			builder: NewServerCreateBuilder().Name("server-1").ServerType("CPX22").Location("nbg1").EnableIPv4(true),
			wantErr: hcloud.ArgumentError("missing field [Image] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing location",
			builder: NewServerCreateBuilder().Name("server-1").ServerType("CPX22").Image(123).EnableIPv4(true),
			wantErr: ErrLocationRequired,
		},
		{
			name:    "empty location name",
			builder: validBuilder().Location(""),
			wantErr: ErrLocationRequired,
		},
		{
			name:    "zero location id",
			builder: validBuilder().LocationID(0),
			wantErr: ErrLocationRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.builder.Build()

			require.ErrorIs(t, err, tt.wantErr)
			require.Nil(t, got)
		})
	}
}

func TestServerCreateBuilder_Build_Networking(t *testing.T) {
	tests := []struct {
		name    string
		ipv4    bool
		ipv6    bool
		private bool
		wantErr error
	}{
		{
			name:    "no networking",
			wantErr: ErrNetworkRequired,
		},
		{
			name: "ipv4 only",
			ipv4: true,
		},
		{
			name: "ipv6 only",
			ipv6: true,
		},
		{
			name:    "private network only",
			private: true,
		},
		{
			name: "ipv4 and ipv6",
			ipv4: true,
			ipv6: true,
		},
		{
			name:    "ipv4 and private network",
			ipv4:    true,
			private: true,
		},
		{
			name:    "ipv6 and private network",
			ipv6:    true,
			private: true,
		},
		{
			name:    "all networking options",
			ipv4:    true,
			ipv6:    true,
			private: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := baseBuilder().
				EnableIPv4(tt.ipv4).
				EnableIPv6(tt.ipv6)

			want := validOpts()
			want.PublicNet.EnableIPv4 = tt.ipv4
			want.PublicNet.EnableIPv6 = tt.ipv6

			if tt.private {
				b.AddNetworks(5)
				want.Networks = []*hcloud.Network{{ID: 5}}
			}

			got, err := b.Build()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}
