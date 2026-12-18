// Package worker registers the conversion job handlers.
package worker

import (
	"context"
	"encoding/json"

	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	conversionsvc "github.com/ahmethakanbesel/ekin/internal/service/conversion/v1"
	jobsvc "github.com/ahmethakanbesel/ekin/internal/service/job/v1"
)

// Register adds the conversion handlers to r.
func Register(r *jobsvc.Runner, svc *conversionsvc.Service) {
	r.Register(conversionsvc.KindSync, func(ctx context.Context, j *jobdomain.Job) error {
		var p conversionsvc.SyncPayload
		if err := json.Unmarshal(j.Payload(), &p); err != nil {
			return jobdomain.Permanent(err)
		}
		return svc.RunSync(ctx, p)
	})
}
