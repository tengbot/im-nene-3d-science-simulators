package sciencelab

import (
	"math"
	"testing"
)

func TestPendulumPeriod(t *testing.T) {
	period, err := PendulumPeriod(1.0, StandardGravity)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(period-2.0064) > 0.001 {
		t.Fatalf("got %.4f, want ~2.0064", period)
	}
}

func TestEscapeVelocityEarth(t *testing.T) {
	v, err := EscapeVelocity(5.972e24, 6.371e6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(v-11186) > 50 {
		t.Fatalf("got %.1f m/s, want ~11186 m/s", v)
	}
}

func TestSnellRefraction(t *testing.T) {
	theta2, err := SnellRefraction(1.0, math.Pi/6, 1.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := math.Asin(0.5 / 1.5)
	if math.Abs(theta2-want) > 1e-9 {
		t.Fatalf("got %f, want %f", theta2, want)
	}
	if _, err := SnellRefraction(1.5, math.Pi/2, 1.0); err == nil {
		t.Fatal("expected total internal reflection error")
	}
}

func TestLogisticStep(t *testing.T) {
	next, err := LogisticStep(100, 0.2, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(next-118) > 1e-9 {
		t.Fatalf("got %f, want 118", next)
	}
}
