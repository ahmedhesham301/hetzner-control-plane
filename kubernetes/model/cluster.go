package model

import "time"

type CreateClusterRequest struct {
	Name        string
	networkId   int64
	ServerType  string
	MasterCount int
	WorkerCount int
	Location    string
}

type ClusterResponse struct {
	ID        int64
	Name      string
	Location  string
	Status    string
	CreatedAt time.Time
}

type Cluster struct {
	ID          int64
	networkId   int64
	Name        string
	Location    string
	Masters     []Node
	Workers     []Node
	Token       string
	ServerType  string
	MasterCount int
	WorkerCount int
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
