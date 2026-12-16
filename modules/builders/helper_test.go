package builders

import "github.com/hetznercloud/hcloud-go/v2/hcloud"

func baseBuilder() *ServerCreateBuilder {
	return NewServerCreateBuilder().
		Name("server-1").
		ServerType("CPX22").
		Image(123).
		Location("nbg1")
}

func validBuilder() *ServerCreateBuilder {
	return baseBuilder().EnableIPv4(true)
}

func defaultOpts() *hcloud.ServerCreateOpts {
	return &hcloud.ServerCreateOpts{
		StartAfterCreate: new(true),
		Automount:        new(true),
		PublicNet:        &hcloud.ServerCreatePublicNet{},
	}
}

func validOpts() *hcloud.ServerCreateOpts {
	opts := defaultOpts()

	opts.Name = "server-1"
	opts.ServerType = &hcloud.ServerType{Name: "CPX22"}
	opts.Image = &hcloud.Image{ID: 123}
	opts.Location = &hcloud.Location{Name: "nbg1"}
	opts.PublicNet.EnableIPv4 = true

	return opts
}
