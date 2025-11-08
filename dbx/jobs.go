package dbx

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/listing"
	"github.com/databricks/databricks-sdk-go/service/jobs"
)

func GetJobRuns() ([]jobs.BaseRun, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}

	iterator := w.Jobs.ListRuns(context.Background(), jobs.ListRunsRequest{})
	var all []jobs.BaseRun
	for {
		run, err := iterator.Next(context.Background())
		if err == listing.ErrNoMoreItems {
			break
		}
		if err != nil {
			return nil, err
		}
		all = append(all, run)
	}
	return all, nil
}

func GetActiveJobRuns() ([]jobs.BaseRun, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}

	iterator := w.Jobs.ListRuns(context.Background(), jobs.ListRunsRequest{
		ActiveOnly: true,
	})
	var all []jobs.BaseRun
	for {
		run, err := iterator.Next(context.Background())
		if err == listing.ErrNoMoreItems {
			break
		}
		if err != nil {
			return nil, err
		}
		all = append(all, run)
	}
	return all, nil
}


func GetSingleJobRun(runID int64) (*jobs.Run, error) {
	w, err := databricks.NewWorkspaceClient()
	if err != nil {
		return nil, err
	}
	return w.Jobs.GetRun(context.Background(), jobs.GetRunRequest{RunId: runID})
}
