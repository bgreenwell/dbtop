package dbx

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/listing"
	"github.com/databricks/databricks-sdk-go/service/sql"
)

func GetRunningQueries() ([]sql.QueryInfo, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}

	iterator := w.QueryHistory.List(context.Background(), sql.ListQueryHistoryRequest{
		FilterBy: &sql.QueryFilter{
			Statuses: []sql.QueryStatus{sql.QueryStatusRunning},
		},
	})

	var all []sql.QueryInfo
	for {
		q, err := iterator.Next(context.Background())
		if err == listing.ErrNoMoreItems {
			break
		}
		if err != nil {
			return nil, err
		}
		all = append(all, q)
	}
	return all, nil
}
