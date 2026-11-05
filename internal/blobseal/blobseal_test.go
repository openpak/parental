package blobseal

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func key(t *testing.T) *Key {
	t.Helper()
	raw := make([]byte, 32)
	rand.Read(raw)
	k, err := Parse(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestARoundTripIsByteExact(t *testing.T) {
	k := key(t)
	plain := []byte(`{"moonId": 1, "unlockCode": "4826", "etag": "\"abc\""}`)
	sealed := k.Seal("switch", "0000000000000001", plain)
	if bytes.Contains(sealed, []byte("4826")) || !IsSealed(sealed) {
		t.Fatalf("sealed blob %s", sealed)
	}
	got, err := Open(k, "switch", "0000000000000001", sealed)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("open: %q, %v", got, err)
	}
	if again := k.Seal("switch", "0000000000000001", plain); bytes.Equal(again, sealed) {
		t.Fatalf("two seals share a nonce")
	}
}

func TestASealedBlobOpensOnlyWhereItWasSealed(t *testing.T) {
	k, other := key(t), key(t)
	sealed := k.Seal("switch", "0000000000000001", []byte(`{}`))
	if _, err := Open(k, "switch", "0000000000000002", sealed); err == nil {
		t.Fatalf("a blob moved to another device opened")
	}
	if _, err := Open(k, "wiiu", "0000000000000001", sealed); err == nil {
		t.Fatalf("a blob moved to another namespace opened")
	}
	if _, err := Open(other, "switch", "0000000000000001", sealed); err == nil || !strings.Contains(err.Error(), k.ID) {
		t.Fatalf("another key: %v", err)
	}
	if _, err := Open(nil, "switch", "0000000000000001", sealed); err == nil {
		t.Fatalf("opened without a key")
	}
}

func TestAClearBlobPassesThrough(t *testing.T) {
	plain := []byte(`{"unlockCode": "4826"}`)
	if IsSealed(plain) {
		t.Fatalf("a clear blob reads as sealed")
	}
	if got, err := Open(nil, "switch", "r", plain); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("clear: %q, %v", got, err)
	}
}

func TestOnlyA32ByteKeyIsTaken(t *testing.T) {
	for _, v := range []string{"", "c2hvcnQ=", base64.StdEncoding.EncodeToString(make([]byte, 31)), "not base64!"} {
		if _, err := Parse(v); err == nil {
			t.Fatalf("%q was taken", v)
		}
	}
	a, _ := Parse(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	b, _ := Parse(base64.StdEncoding.EncodeToString(append(make([]byte, 31), 1)))
	if a.ID == b.ID || len(a.ID) != 16 {
		t.Fatalf("key ids %q %q", a.ID, b.ID)
	}
}

func TestResealMovesToTheNewKey(t *testing.T) {
	mk := func(b byte) *Key {
		k, err := Parse(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)))
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	oldK, newK, other := mk(1), mk(2), mk(3)
	plain := []byte(`{"pin":"1234"}`)
	sealedOld := oldK.Seal("ns", "ref", plain)

	out, how, err := Reseal(oldK, newK, "ns", "ref", sealedOld)
	if err != nil || how != Rekeyed {
		t.Fatalf("how=%s err=%v", how, err)
	}
	if got, err := Open(newK, "ns", "ref", out); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("not readable under the new key: %v", err)
	}
	if _, err := Open(oldK, "ns", "ref", out); err == nil {
		t.Fatal("still readable under the old key")
	}
	// repeating changes nothing
	again, how, err := Reseal(oldK, newK, "ns", "ref", out)
	if err != nil || how != AlreadyNew || !bytes.Equal(again, out) {
		t.Fatalf("second run how=%s err=%v", how, err)
	}
	// a blob in clear is sealed under the new key
	out, how, err = Reseal(oldK, newK, "ns", "ref", plain)
	if err != nil || how != Sealed {
		t.Fatalf("clear: how=%s err=%v", how, err)
	}
	if got, _ := Open(newK, "ns", "ref", out); !bytes.Equal(got, plain) {
		t.Fatal("clear blob did not round trip")
	}
	// a blob under a third key, same keys, or a moved row are refused
	if _, _, err := Reseal(oldK, newK, "ns", "ref", other.Seal("ns", "ref", plain)); err == nil {
		t.Fatal("a blob under a third key must be refused")
	}
	if _, _, err := Reseal(oldK, oldK, "ns", "ref", sealedOld); err == nil {
		t.Fatal("equal keys must be refused")
	}
	if _, _, err := Reseal(oldK, newK, "ns", "other-ref", sealedOld); err == nil {
		t.Fatal("a blob moved to another row must not reseal")
	}
}
