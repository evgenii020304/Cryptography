package ec

import (
	"math/big"
	"testing"
)

func TestAddIdentity(t *testing.T) {
	p, a, _, _, G := toyCurve()
	O := infPoint()
	r, err := addBI(p, a, O, O)
	if err != nil {
		t.Fatal(err)
	}
	if !r.inf {
		t.Fatal("O+O должно быть O")
	}
	r, err = addBI(p, a, O, G)
	if err != nil || !pointsEqual(r, G) {
		t.Fatalf("O+G: %v %s", err, fmtPoint(r))
	}
	r, err = addBI(p, a, G, O)
	if err != nil || !pointsEqual(r, G) {
		t.Fatalf("G+O: %v %s", err, fmtPoint(r))
	}
}

func TestGeneratorOrder(t *testing.T) {
	p, a, b, n, G := toyCurve()
	if !onCurve(p, a, b, G) {
		t.Fatal("G не на кривой")
	}
	ord, err := orderOf(p, a, G, 30)
	if err != nil {
		t.Fatal(err)
	}
	if ord != int(n.Int64()) {
		t.Fatalf("порядок G = %d, ожидалось %s", ord, n)
	}
	nG, err := scalarMulBI(p, a, n, G)
	if err != nil || !nG.inf {
		t.Fatalf("nG должно быть O, получили %s", fmtPoint(nG))
	}
	neg := negBI(p, G)
	nm1G, err := scalarMulBI(p, a, new(big.Int).Sub(n, big.NewInt(1)), G)
	if err != nil || !pointsEqual(neg, nm1G) {
		t.Fatalf("(n-1)G = %s, −G = %s", fmtPoint(nm1G), fmtPoint(neg))
	}
}

func TestEncryptDecryptRoundtrip(t *testing.T) {
	kp, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	enc, err := Encrypt("Hi", kp.Curve, kp.PubX, kp.PubY)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := Decrypt(enc.C1X, enc.C1Y, enc.C2X, enc.C2Y, kp.Curve, kp.Priv)
	if err != nil {
		t.Fatal(err)
	}
	if dec.MVal != enc.MVal {
		t.Fatalf("m: encrypt %s, decrypt %s", enc.MVal, dec.MVal)
	}
}

func TestBSGSRecoversD(t *testing.T) {
	kp, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	res, err := Attack("bsgs", kp.Curve, kp.PubX, kp.PubY)
	if err != nil {
		t.Fatal(err)
	}
	if res.Secret != kp.Priv {
		t.Fatalf("BSGS d=%s, настоящий d=%s", res.Secret, kp.Priv)
	}
}

func TestRhoRecoversD(t *testing.T) {
	kp, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	res, err := Attack("rho", kp.Curve, kp.PubX, kp.PubY)
	if err != nil {
		t.Fatal(err)
	}
	if res.Secret != kp.Priv {
		t.Fatalf("Rho d=%s, настоящий d=%s", res.Secret, kp.Priv)
	}
}

func TestInvalidCurveOffPoint(t *testing.T) {
	res, err := Attack("invalid_curve", CurveParams{P: "17", A: "2", B: "2", Gx: "5", Gy: "1", N: "19"}, "0", "0")
	if err != nil {
		t.Fatal(err)
	}
	if res.Method != "invalid_curve" {
		t.Fatal(res.Method)
	}
}
