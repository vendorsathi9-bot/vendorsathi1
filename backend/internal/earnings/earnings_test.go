package earnings

import "testing"

func TestEstimateUsesRoadDistanceAndMinimum(t *testing.T) {
	cases := []struct{ metres, min, rate, want int64 }{{1000, 5000, 1000, 5000}, {2500, 1000, 1000, 2500}, {1499, 0, 1000, 1499}, {0, 100, 1000, 100}}
	for _, tc := range cases {
		got, err := Estimate(tc.metres, tc.min, tc.rate)
		if err != nil || got != tc.want {
			t.Fatalf("%+v: %d %v", tc, got, err)
		}
	}
	if _, err := Estimate(-1, 0, 1); err == nil {
		t.Fatal("negative distance accepted")
	}
}
