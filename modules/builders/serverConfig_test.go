package builders

import (
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/stretchr/testify/require"
)

func TestNewServerCreateBuilder(t *testing.T) {
	t.Run("call", func(t *testing.T) {
		got := NewServerCreateBuilder()

		want := &ServerCreateBuilder{
			opts: hcloud.ServerCreateOpts{
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
			},
		}

		require.Equal(t, want, got)
	})
}

func TestServerCreateBuilder_Build(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		chain   func(b *ServerCreateBuilder)
		want    *hcloud.ServerCreateOpts
		wantErr error
	}{
		{
			name:    "missing all fields",
			want:    nil,
			wantErr: hcloud.ArgumentError("missing field [Name] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing name",
			chain:   func(b *ServerCreateBuilder) { b.ServerType("CPX22").Image(1234213).Location("npg") },
			want:    nil,
			wantErr: hcloud.ArgumentError("missing field [Name] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing serverType",
			chain:   func(b *ServerCreateBuilder) { b.Name("server-1").Image(123).Location("npg") },
			want:    nil,
			wantErr: hcloud.ArgumentError("missing field [ServerType] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing image",
			chain:   func(b *ServerCreateBuilder) { b.Name("server-1").ServerType("CPX22").Location("npg") },
			want:    nil,
			wantErr: hcloud.ArgumentError("missing field [Image] in [hcloud.ServerCreateOpts]"),
		},
		{
			name:    "missing location",
			chain:   func(b *ServerCreateBuilder) { b.Name("server-1").ServerType("CPX22").Image(123) },
			want:    nil,
			wantErr: ErrLocationRequired,
		},
		{
			name:  "all 4 required",
			chain: func(b *ServerCreateBuilder) { b.Name("server-1").ServerType("CPX22").Image(123).Location("npg") },
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
			},
			wantErr: nil,
		},
		{
			name: "enable ipv4",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").EnableIPv4(true)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: true,
					EnableIPv6: false,
				},
			},
			wantErr: nil,
		},
		{
			name: "enable ipv6",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").EnableIPv6(true)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: true,
				},
			},
			wantErr: nil,
		},
		{
			name: "disable start after create",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").StartAfterCreate(false)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(false),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
			},
			wantErr: nil,
		},
		{
			name: "disable auto mount",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").Automount(false)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(false),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
			},
			wantErr: nil,
		},
		{
			name: "add ssh key",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").AddSSHKeys(1234)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				SSHKeys: []*hcloud.SSHKey{{ID: 1234}},
			},
			wantErr: nil,
		},
		{
			name: "add firewalls",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").AddFirewalls(1234)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				Firewalls: []*hcloud.ServerCreateFirewall{{Firewall: hcloud.Firewall{ID: 1234}}},
			},
			wantErr: nil,
		},
		{
			name: "add volumes",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").AddVolumes(1234)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				Volumes: []*hcloud.Volume{{ID: 1234}},
			},
			wantErr: nil,
		},
		{
			name: "add networks",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").AddNetworks(1234)
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				Networks: []*hcloud.Network{{ID: 1234}},
			},
			wantErr: nil,
		},
		{
			name: "add userdata",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").UserData("the user data")
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				UserData: "the user data",
			},
			wantErr: nil,
		},
		{
			name: "labels",
			chain: func(b *ServerCreateBuilder) {
				b.Name("server-1").ServerType("CPX22").Image(123).Location("npg").Labels(map[string]string{"foo": "bar"})
			},
			want: &hcloud.ServerCreateOpts{
				Name:             "server-1",
				ServerType:       &hcloud.ServerType{Name: "CPX22"},
				Image:            &hcloud.Image{ID: 123},
				Location:         &hcloud.Location{Name: "npg"},
				StartAfterCreate: new(true),
				Automount:        new(true),
				PublicNet: &hcloud.ServerCreatePublicNet{
					EnableIPv4: false,
					EnableIPv6: false,
				},
				Labels: map[string]string{"foo": "bar"},
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewServerCreateBuilder()
			if tt.chain != nil {
				tt.chain(b)
			}

			got, gotErr := b.Build()

			requireMatchingError(t, gotErr, tt.wantErr)
			require.Equal(t, tt.want, got)

		})
	}
}

func requireMatchingError(t *testing.T, err error, wantedErr error) {
	t.Helper()
	// var wantValErr *hcloud.ArgumentError
	switch {
	case wantedErr == nil:
		require.NoError(t, err)
	// case errors.As(wantedErr, &wantValErr):
	// 	var gotValErr *pricing.ValidationError
	// 	require.ErrorAs(t, err, &gotValErr)
	// 	require.Equal(t, wantValErr, gotValErr)
	default:
		require.ErrorIs(t, err, wantedErr)
	}
}
