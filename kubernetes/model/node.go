package model

import "github.com/hetznercloud/hcloud-go/v2/hcloud"

type Node struct {
	Server *hcloud.Server
	Status string
}
