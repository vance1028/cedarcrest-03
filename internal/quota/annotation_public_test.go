package quota

import "testing"

func TestReleaseBackfillsWaitlistInArrivalOrder(t *testing.T) {
	m := NewManager()
	m.SetDailyLimit("GOLDBAR-10G", TierGold, 1)
	m.Reserve("allocated", "GOLDBAR-10G", "owner", TierGold, 1)
	m.Reserve("first", "GOLDBAR-10G", "customer-a", TierGold, 1)
	m.Reserve("second", "GOLDBAR-10G", "customer-b", TierGold, 1)
	if _, err := m.Release("allocated"); err != nil {
		t.Fatalf("release: %v", err)
	}
	first, _ := m.GetReservation("first")
	second, _ := m.GetReservation("second")
	if first.Status != StatusAllocated || second.Status != StatusWaitlisted {
		t.Fatalf("statuses after backfill: first=%s second=%s", first.Status, second.Status)
	}
}
