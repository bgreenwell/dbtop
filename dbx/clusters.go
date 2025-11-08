package dbx

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/compute"
)

func GetClusters() ([]compute.ClusterDetails, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}

	return w.Clusters.ListAll(context.Background(), compute.ListClustersRequest{})
}