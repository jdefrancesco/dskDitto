package dupview

import "time"

// MinAutoRefreshInterval is the shortest wait between automatic re-checks of
// the listed files. Re-checking on a timer catches files removed elsewhere
// even where the terminal does not report focus (tmux without focus-events,
// some terminal apps) or the window never loses it.
const MinAutoRefreshInterval = 3 * time.Second

// autoRefreshCostFactor keeps automatic re-checks to about a tenth of the
// time: after a check that took d, the next waits at least d times this.
const autoRefreshCostFactor = 10

// NextAutoRefresh returns how long to wait before the next automatic
// re-check, given how long the last one took. A long list on a slow or
// network disk is then re-checked less often instead of back to back.
func NextAutoRefresh(lastCheck time.Duration) time.Duration {
	return max(MinAutoRefreshInterval, lastCheck*autoRefreshCostFactor)
}
