package schedule

import (
	"context"
	"log/slog"

	"github.com/aquariumcare/planner/internal/pkg/events"
)

func HandleEnvelope(svc *Service, log *slog.Logger) func(ctx context.Context, env events.Envelope) error {
	if log == nil {
		log = slog.Default()
	}
	return func(ctx context.Context, env events.Envelope) error {
		switch env.Type {
		case events.TypeTankCreated:
			log.Info("tank.created received", "aquarium_id", env.AquariumID, "event_id", env.EventID)
			err := svc.HandleTankCreated(ctx, env.AquariumID)
			svc.InvalidateOnEvent(ctx, env.AquariumID)
			return err
		case events.TypeTaskDue:
			log.Info("task.due received", "aquarium_id", env.AquariumID, "event_id", env.EventID)
			svc.InvalidateOnEvent(ctx, env.AquariumID)
			return nil
		case events.TypeTaskCompleted:
			log.Info("task.completed received", "aquarium_id", env.AquariumID, "event_id", env.EventID)
			svc.InvalidateOnEvent(ctx, env.AquariumID)
			return nil
		default:
			log.Warn("unknown event", "type", env.Type)
			return nil
		}
	}
}
