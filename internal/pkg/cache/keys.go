package cache

import "strings"

const (
	PrefixTank     = "aqua:tank:"
	PrefixTankList = "aqua:tanks:"
	PrefixTasks    = "sched:tasks:"
)

func TankKey(id string) string {
	return PrefixTank + id
}

func TankListKey(ownerID string) string {
	return PrefixTankList + ownerID
}

func TaskListKey(tankID string, statuses []string) string {
	if len(statuses) == 0 {
		return PrefixTasks + tankID + ":all"
	}
	return PrefixTasks + tankID + ":" + strings.Join(statuses, "+")
}

func TaskListPrefix(tankID string) string {
	return PrefixTasks + tankID
}
