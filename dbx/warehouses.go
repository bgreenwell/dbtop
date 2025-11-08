package dbx

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/sql"
)

func GetWarehouses() ([]sql.EndpointInfo, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}

	return w.Warehouses.ListAll(context.Background(), sql.ListWarehousesRequest{})
}
