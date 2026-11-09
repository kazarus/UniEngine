package UniEngine

// #MAK 双钥:VerifyHookAll 返回多个可接受 MAC,任一匹配即通过。
import (
	"crypto/hmac"
	"crypto/sha256"
	"testing"
)

func multimacTest(t *testing.T, Key []byte, Payload []byte) []byte {
	t.Helper()
	Mac := hmac.New(sha256.New, Key)
	Mac.Write(Payload)
	return Mac.Sum(nil)
}

func TestVerifySumsAcceptsAnyConfiguredMac(t *testing.T) {
	OldKey := []byte("old-mak")
	NewKey := []byte("new-mak")
	Payload := []byte("payload")

	Eng := &TUniEngine{
		VerifyHook: func(P []byte) ([]byte, error) { return multimacTest(t, NewKey, P), nil },
		VerifyHookAll: func(P []byte) ([][]byte, error) {
			return [][]byte{multimacTest(t, NewKey, P), multimacTest(t, OldKey, P)}, nil
		},
	}
	Sums, eror := Eng.verifySums(Payload)
	if eror != nil || len(Sums) != 2 {
		t.Fatalf("verifySums:len=%d err=%v", len(Sums), eror)
	}
	Old := multimacTest(t, OldKey, Payload)
	New := multimacTest(t, NewKey, Payload)
	if !hmac.Equal(Sums[0], New) || !hmac.Equal(Sums[1], Old) {
		t.Fatal("多 MAC 列表不符")
	}

	Plain := &TUniEngine{VerifyHook: func(P []byte) ([]byte, error) { return multimacTest(t, NewKey, P), nil }}
	Sums, eror = Plain.verifySums(Payload)
	if eror != nil || len(Sums) != 1 || !hmac.Equal(Sums[0], New) {
		t.Fatalf("单钥回退不符:len=%d err=%v", len(Sums), eror)
	}

	Empty := &TUniEngine{VerifyHookAll: func(P []byte) ([][]byte, error) { return nil, nil }}
	if _, eror := Empty.verifySums(Payload); eror == nil {
		t.Fatal("VerifyHookAll 空列表应报错")
	}
}
