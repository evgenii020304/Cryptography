package polynomial

import (
	"testing"
)

func TestRoundTrip(t *testing.T) {
	n, q := 11, 257
	kp, err := Generate(n, q)
	if err != nil {
		t.Fatal(err)
	}
	msg := "Hi"
	enc, err := Encrypt(msg, n, q, kp.H)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := Decrypt(enc.Cipher, n, q, kp.F)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Plaintext != msg {
		t.Fatalf("got %q want %q; coeffs=%v", dec.Plaintext, msg, dec.Coeffs)
	}
}

func TestRoundTripMany(t *testing.T) {
	cases := []struct {
		n, q int
		msg  string
	}{
		{5, 127, "A"},
		{7, 151, "A"},
		{9, 181, "Hi"},
		{11, 257, "Hi"},
		{15, 281, "Hi!"},
		{21, 461, "test"}, // 3^21 > 4-byte "test", 18*21+4=382, 461>382
	}
	for _, c := range cases {
		okCount := 0
		for i := 0; i < 15; i++ {
			kp, err := Generate(c.n, c.q)
			if err != nil {
				t.Fatalf("n=%d q=%d: %v", c.n, c.q, err)
			}
			enc, err := Encrypt(c.msg, c.n, c.q, kp.H)
			if err != nil {
				t.Fatalf("encrypt n=%d msg=%q: %v", c.n, c.msg, err)
			}
			dec, err := Decrypt(enc.Cipher, c.n, c.q, kp.F)
			if err != nil {
				t.Fatalf("decrypt: %v", err)
			}
			if dec.Plaintext != c.msg {
				t.Errorf("n=%d q=%d iter=%d: got %q want %q digits=%v", c.n, c.q, i, dec.Plaintext, c.msg, dec.Coeffs)
			} else {
				okCount++
			}
		}
		if okCount != 15 {
			t.Fatalf("n=%d: only %d/15 ok", c.n, okCount)
		}
		t.Logf("n=%d q=%d msg=%q: %d/15 ok", c.n, c.q, c.msg, okCount)
	}
}

func TestBruteAttack(t *testing.T) {
	n, q := 7, 151
	kp, err := Generate(n, q)
	if err != nil {
		t.Fatal(err)
	}
	msg := "A"
	enc, err := Encrypt(msg, n, q, kp.H)
	if err != nil {
		t.Fatal(err)
	}
	atk, err := Attack("brute_r", n, q, kp.H, enc.Cipher, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if atk.Secret == "" {
		t.Fatalf("attack failed: %s", atk.Details)
	}
}

func TestVerifyInverse(t *testing.T) {
	n, q := 11, 257
	for i := 0; i < 10; i++ {
		kp, err := Generate(n, q)
		if err != nil {
			t.Fatal(err)
		}
		inv, err := InverseModXN(normalizePoly(kp.F, q), n, q)
		if err != nil {
			t.Fatal(err)
		}
		prod := Mul(kp.F, inv, n, q)
		if prod[0] != 1 {
			t.Fatalf("prod[0]=%d", prod[0])
		}
		for j := 1; j < n; j++ {
			if prod[j] != 0 {
				t.Fatalf("prod=%v", prod)
			}
		}
	}
}

func TestHandlerDefaults(t *testing.T) {
	// defaults used by PolyGenerate
	n, q := 11, 257
	kp, err := Generate(n, q)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"A", "Hi", "OK"} {
		enc, err := Encrypt(msg, n, q, kp.H)
		if err != nil {
			t.Fatalf("msg %q: %v", msg, err)
		}
		dec, err := Decrypt(enc.Cipher, n, q, kp.F)
		if err != nil {
			t.Fatal(err)
		}
		if dec.Plaintext != msg {
			t.Fatalf("got %q want %q", dec.Plaintext, msg)
		}
	}
}
