package mersenne

import "testing"

func TestLucasLehmerKnown(t *testing.T) {
	primes := map[int]bool{
		2: true, 3: true, 5: true, 7: true, 13: true, 17: true, 19: true, 31: true,
		11: false, 23: false, 29: false,
		4: false, 6: false, 9: false, 15: false, 25: false,
	}
	for p, want := range primes {
		r, err := LucasLehmer(p)
		if err != nil {
			t.Fatalf("p=%d: %v", p, err)
		}
		if r.IsPrime != want {
			t.Errorf("p=%d: got isPrime=%v, want %v (%s)", p, r.IsPrime, want, r.Details)
		}
	}
}

func TestComputeCompositeFactor(t *testing.T) {
	r, err := Compute(15)
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != "32767" {
		t.Errorf("M_15 = %s, want 32767", r.Value)
	}
}

func TestLucasLehmerRejectsHuge(t *testing.T) {
	if _, err := LucasLehmer(maxLucasP + 1); err == nil {
		t.Fatal("expected error for large p")
	}
}
