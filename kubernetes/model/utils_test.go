package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func validCreateClusterRequest() CreateClusterRequest {
	return CreateClusterRequest{
		Name:        "cluster",
		ServerType:  "cpx22",
		MasterCount: 3,
		WorkerCount: 5,
		networkId:   1,
		Location:    "nbg1",
	}
}
func validCluster() Cluster {
	return Cluster{
		Name:        "cluster",
		ServerType:  "cpx22",
		MasterCount: 3,
		WorkerCount: 5,
		networkId:   1,
		Location:    "nbg1",
	}
}

func Test_toCluster(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		changeRequest func(r *CreateClusterRequest)
		changeWant    func(w *Cluster)
		wantErr       error
	}{
		{
			name: "valid request",
		},
		{
			name:          "empty name",
			changeRequest: func(r *CreateClusterRequest) { r.Name = "" },
			wantErr:       NameError,
		},
		{
			name:          "whitespace-only name",
			changeRequest: func(r *CreateClusterRequest) { r.Name = "       " },
			wantErr:       NameError,
		},
		{
			name:          "empty server type",
			changeRequest: func(r *CreateClusterRequest) { r.ServerType = "" },
			wantErr:       ServerTypeError,
		},
		{
			name:          "empty server type 2",
			changeRequest: func(r *CreateClusterRequest) { r.ServerType = "    " },
			wantErr:       ServerTypeError,
		},
		{
			name:          "master count = 1",
			changeRequest: func(r *CreateClusterRequest) { r.MasterCount = 1 },
			changeWant:    func(w *Cluster) { w.MasterCount = 1 },
		},
		{
			name:          "master count = 0",
			changeRequest: func(r *CreateClusterRequest) { r.MasterCount = 0 },
			wantErr:       MasterCountError,
		},
		{
			name:          "negative master count",
			changeRequest: func(r *CreateClusterRequest) { r.MasterCount = -1 },
			wantErr:       MasterCountError,
		},
		{
			name:          "worker count = 0",
			changeRequest: func(r *CreateClusterRequest) { r.WorkerCount = 0 },
			changeWant:    func(w *Cluster) { w.WorkerCount = 0 },
		},
		{
			name:          "negative worker count",
			changeRequest: func(r *CreateClusterRequest) { r.WorkerCount = -1 },
			wantErr:       WorkerCountError,
		},
		{
			name:          "empty location",
			changeRequest: func(r *CreateClusterRequest) { r.Location = "" },
			wantErr:       LocationError,
		},
		{
			name:          "whitespace-only location",
			changeRequest: func(r *CreateClusterRequest) { r.Location = "   " },
			wantErr:       LocationError,
		},
		{
			name:          "network id = 0",
			changeRequest: func(r *CreateClusterRequest) { r.networkId = 0 },
			wantErr:       NetworkError,
		},
		{
			name:          "negative network id",
			changeRequest: func(r *CreateClusterRequest) { r.networkId = -1 },
			wantErr:       NetworkError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createReq := validCreateClusterRequest()
			if tt.changeRequest != nil {
				tt.changeRequest(&createReq)
			}

			want := validCluster()
			if tt.changeWant != nil {
				tt.changeWant(&want)
			}
			got, gotErr := toCluster(createReq)

			require.ErrorIs(t, gotErr, tt.wantErr)
			if tt.wantErr != nil {
				require.Nil(t, got)
				return
			}
			require.Equal(t, &want, got)

		})
	}
}
