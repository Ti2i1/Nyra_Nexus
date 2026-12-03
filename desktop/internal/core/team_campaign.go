package core

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// A campaign is a user-authorized sequence of proposal cycles. It does not
// install a service, change source files, or claim that a proposal is verified.
// A restart interrupts it; no implicit authorization carries across restarts.
func (r *teamRuntime) perform(ctx context.Context, spec TeamSpec, goal, userContext string, generate teamGenerator, checkpoint func(), tools ...*projectTools) {
	r.mu.Lock()
	r.run.Continuous, r.run.CycleLimit = spec.Continuous, spec.CycleLimit
	r.run.Cycle = 1
	r.mu.Unlock()
	if !spec.Continuous {
		r.performCycle(ctx, spec, goal, userContext, generate, checkpoint, tools...)
		return
	}
	var previous string
	for cycle := 1; ; cycle++ {
		r.mu.Lock()
		r.run.Cycle = cycle
		r.run.CycleCalls = 0
		r.run.LastCycleStatus = ""
		r.run.Report = ""
		r.run.Status = "running"
		for i := range r.run.Agents {
			r.run.Agents[i].Status = "queued"
			r.run.Agents[i].Error = ""
		}
		r.event(-1, -1, "cycle.started", fmt.Sprintf("Cycle %d", cycle))
		r.mu.Unlock()
		trace(ctx, "cycle.started", fmt.Sprintf("cycle=%d", cycle))
		promptContext := userContext
		if previous != "" {
			promptContext += "\nPrevious cycle proposal (unverified, not applied):\n" + clipped(previous, 4000) + "\nAdvance one distinct next step or state the concrete blocker. Do not repeat the proposal or imply it was implemented."
		}
		r.performCycle(ctx, spec, goal, promptContext, generate, checkpoint, tools...)
		snapshot := r.snapshot()
		if snapshot.Status != "running" {
			return
		}
		// Stop on exact repetition or lack of a usable report, rather than burn
		// resources indefinitely. This is not a semantic convergence detector.
		stopStatus, stopReason := "", ""
		if ctx.Err() != nil {
			stopStatus, stopReason = "cancelled", ctx.Err().Error()
		} else if strings.TrimSpace(snapshot.Report) == "" || (previous != "" && strings.TrimSpace(previous) == strings.TrimSpace(snapshot.Report)) {
			stopStatus, stopReason = "stalled", "No new proposal; inspect the project evidence before continuing."
		} else if spec.CycleLimit > 0 && cycle >= spec.CycleLimit {
			stopStatus = "completed"
		}
		if stopStatus != "" {
			r.finishCampaign(stopStatus, stopReason)
			if checkpoint != nil {
				checkpoint()
			}
			return
		}
		previous = snapshot.Report
		if checkpoint != nil {
			checkpoint()
		}
		select {
		case <-ctx.Done():
			r.finishCampaign("cancelled", ctx.Err().Error())
			return
		case <-time.After(2 * time.Second):
		}
	}
}
func (r *teamRuntime) finishCampaign(status, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.run.Status = status
	r.run.Error = reason
	r.run.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	r.event(-1, -1, "finished", status)
}
