package UniEngine

// #YZ4 MAC 信封:MAC:v1:local:<keyId>:<ver>:<base64>,与 ENC 信封同构;
// #旧 MAC:base64 继续走 VerifyHook 兜底。
import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"
)

func TestVerifyMacEnvelopeFormat(t *testing.T) {
	Eng := &TUniEngine{VerifyMacPrefix: "MAC:v1:local:kmak-abcdef12:2:"}
	Sum := []byte("raw-mac")
	Text := Eng.verifyMacText(Sum)
	if !strings.HasPrefix(Text, "MAC:v1:local:kmak-abcdef12:2:") {
		t.Fatalf("信封前缀不符:%s", Text)
	}

	KeyID, Ver, Encoded, Envelope, eror := verifyParseMac(Text)
	if eror != nil || !Envelope || KeyID != "kmak-abcdef12" || Ver != 2 {
		t.Fatalf("解析:%s/%d/%v/%v", KeyID, Ver, Envelope, eror)
	}
	if Encoded == "" {
		t.Fatal("base64 载荷为空")
	}

	Old := verifyTextOf(Sum)
	KeyID, Ver, Encoded, Envelope, eror = verifyParseMac(Old)
	if eror != nil || Envelope || KeyID != "" || Ver != 0 || Encoded == "" {
		t.Fatalf("旧格式解析不符:%s/%d/%v/%v", KeyID, Ver, Envelope, eror)
	}

	for _, Bad := range []string{"XXX", "MAC:v1:local:kmak:0:AAAA", "MAC:v1:local::1:AAAA", "MAC:v1:local:kmak:1"} {
		if _, _, _, _, eror := verifyParseMac(Bad); eror == nil {
			t.Errorf("非法信封应拒:%s", Bad)
		}
	}
}

func TestVerifyKeyedMacEnvelopeRead(t *testing.T) {
	Row := TVerifyRow{WhoBuild: 1, UserIndx: 2, DataStat: 1, MastName: "mast"}
	Eng := newVerifyTestEngine(&mockDriver{})
	Eng.VerifyMacPrefix = "MAC:v1:local:kmak-abcdef12:2:"

	Payload, eror := verifyPayload("tbl_verify_row",
		[]string{"who_build", "user_indx", "data_stat", "mast_name"},
		[]int{0, 1, 2, 3}, reflect.ValueOf(Row))
	if eror != nil {
		t.Fatal(eror)
	}
	Sum, eror := Eng.verifySign(Payload)
	if eror != nil {
		t.Fatal(eror)
	}
	Stored := Eng.verifyMacText(Sum)

	D := &mockDriver{
		columns:   verifyRowColumns(),
		queryRows: [][]driver.Value{{int64(1), int64(2), int64(1), "mast", Stored}},
	}
	Eng.Db = sql.OpenDB(mockConnector{d: D})
	Eng.VerifyHook = func(KeyID string, Ver int64, P []byte) ([][]byte, error) {
		if KeyID != "kmak-abcdef12" || Ver != 2 {
			t.Fatalf("应按信封选钥:%s/%d", KeyID, Ver)
		}
		return [][]byte{Sum}, nil
	}

	var List []TVerifyRow
	if eror := Eng.SelectL(&List, "select "+verifyRowCols+" from tbl_verify_row"); eror != nil {
		t.Fatalf("带信封 MAC 的读应通过:%v", eror)
	}
	if len(List) != 1 {
		t.Fatalf("行数不符:%d", len(List))
	}
}
