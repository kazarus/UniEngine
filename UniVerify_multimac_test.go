package UniEngine

// #MAK 双钥:单钩子 KeyID 为空返回新/旧两 MAC,KeyID 非空只算该钥。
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
		VerifyHook: func(KeyID string, Ver int64, P []byte) ([][]byte, error) {
			switch KeyID {
			case "old":
				return [][]byte{multimacTest(t, OldKey, P)}, nil
			case "new":
				return [][]byte{multimacTest(t, NewKey, P)}, nil
			default:
				return [][]byte{multimacTest(t, NewKey, P), multimacTest(t, OldKey, P)}, nil
			}
		},
	}
	Sums, eror := Eng.verifySums("", 0, Payload)
	if eror != nil || len(Sums) != 2 {
		t.Fatalf("verifySums:len=%d err=%v", len(Sums), eror)
	}
	Old := multimacTest(t, OldKey, Payload)
	New := multimacTest(t, NewKey, Payload)
	if !hmac.Equal(Sums[0], New) || !hmac.Equal(Sums[1], Old) {
		t.Fatal("多 MAC 列表不符")
	}

	Keyed, eror := Eng.verifySums("old", 1, Payload)
	if eror != nil || len(Keyed) != 1 || !hmac.Equal(Keyed[0], Old) {
		t.Fatalf("按 keyId 选钥不符:len=%d err=%v", len(Keyed), eror)
	}

	Plain := &TUniEngine{VerifyHook: func(_ string, _ int64, P []byte) ([][]byte, error) {
		return [][]byte{multimacTest(t, NewKey, P)}, nil
	}}
	Sums, eror = Plain.verifySums("", 0, Payload)
	if eror != nil || len(Sums) != 1 || !hmac.Equal(Sums[0], New) {
		t.Fatalf("单钥回退不符:len=%d err=%v", len(Sums), eror)
	}

	Empty := &TUniEngine{VerifyHook: func(_ string, _ int64, P []byte) ([][]byte, error) { return nil, nil }}
	if _, eror := Empty.verifySums("", 0, Payload); eror == nil {
		t.Fatal("钩子空列表应报错")
	}
}
