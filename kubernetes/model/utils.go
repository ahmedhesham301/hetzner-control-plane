package model

import (
	"errors"
	"strings"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusCreating Status = "creating"
	StatusReady    Status = "ready"
	StatusDeleting Status = "deleting"
	StatusFailed   Status = "failed"
)

var (
	NameError        = errors.New("Invalid cluster name")
	ServerTypeError  = errors.New("Invalid server type")
	MasterCountError = errors.New("Invalid master count must be at least 1")
	WorkerCountError = errors.New("Invalid worker count must be 0 or more")
	LocationError    = errors.New("Invalid location")
	NetworkError     = errors.New("Invalid network id")
)

func toCluster(req CreateClusterRequest) (*Cluster, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, NameError
	}
	if strings.TrimSpace(req.ServerType) == "" {
		return nil, ServerTypeError
	}
	if strings.TrimSpace(req.Location) == "" {
		return nil, LocationError
	}
	if req.MasterCount < 1 {
		return nil, MasterCountError
	}
	if req.WorkerCount < 0 {
		return nil, WorkerCountError
	}
	if req.networkId <= 0 {
		return nil, NetworkError
	}
	return &Cluster{
		Name:        req.Name,
		ServerType:  req.ServerType,
		MasterCount: req.MasterCount,
		WorkerCount: req.WorkerCount,
		networkId:   req.networkId,
		Location:    req.Location,
	}, nil
}
