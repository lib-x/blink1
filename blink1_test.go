package blink1

import (
	"bytes"
	"testing"

	"github.com/google/gousb"
)

type fakeTransport struct {
	typ       DeviceType
	pattMax   int
	sent      [][]byte
	responses [][]byte
	sendErr   error
	recvErr   error
}

func (f *fakeTransport) sendReport(buf []byte) error {
	f.sent = append(f.sent, append([]byte(nil), buf...))
	return f.sendErr
}

func (f *fakeTransport) recvReport(buf []byte) error {
	if f.recvErr != nil {
		return f.recvErr
	}
	if len(f.responses) == 0 {
		return nil
	}
	copy(buf, f.responses[0])
	f.responses = f.responses[1:]
	return nil
}

func (f *fakeTransport) deviceType() DeviceType {
	if f.typ == DeviceUnknown {
		return DeviceMk3
	}
	return f.typ
}

func (f *fakeTransport) patternMax() int {
	if f.pattMax != 0 {
		return f.pattMax
	}
	return f.deviceType().PatternMax()
}

func TestFadeToRGBReport(t *testing.T) {
	fake := &fakeTransport{}
	err := fadeToRGB(fake, 0x11, 0x22, 0x33, 500, 2)
	if err != nil {
		t.Fatalf("fadeToRGB returned error: %v", err)
	}
	want := []byte{1, 'c', 0x11, 0x22, 0x33, 0x00, 0x32, 0x02, 0x00}
	if !bytes.Equal(fake.sent[0], want) {
		t.Fatalf("report = % x, want % x", fake.sent[0], want)
	}
}

func TestSetRGBNowAllLEDsReport(t *testing.T) {
	fake := &fakeTransport{}
	err := setRGBNow(fake, 1, 2, 3, 0)
	if err != nil {
		t.Fatalf("setRGBNow returned error: %v", err)
	}
	want := []byte{1, 'n', 1, 2, 3, 0, 0, 0, 0}
	if !bytes.Equal(fake.sent[0], want) {
		t.Fatalf("report = % x, want % x", fake.sent[0], want)
	}
}

func TestSetRGBNowSingleLEDUsesZeroFade(t *testing.T) {
	fake := &fakeTransport{}
	err := setRGBNow(fake, 1, 2, 3, 4)
	if err != nil {
		t.Fatalf("setRGBNow returned error: %v", err)
	}
	want := []byte{1, 'c', 1, 2, 3, 0, 0, 4, 0}
	if !bytes.Equal(fake.sent[0], want) {
		t.Fatalf("report = % x, want % x", fake.sent[0], want)
	}
}

func TestReadColorPatternLineReportAndDecode(t *testing.T) {
	resp := []byte{1, 'R', 0xaa, 0xbb, 0xcc, 0x01, 0x2c, 7, 0}
	fake := &fakeTransport{responses: [][]byte{resp}}
	line, err := readColorPatternLine(fake, 7)
	if err != nil {
		t.Fatalf("readColorPatternLine returned error: %v", err)
	}
	wantReport := []byte{1, 'R', 0, 0, 0, 0, 0, 7, 0}
	if !bytes.Equal(fake.sent[0], wantReport) {
		t.Fatalf("report = % x, want % x", fake.sent[0], wantReport)
	}
	if line.R != 0xaa || line.G != 0xbb || line.B != 0xcc || line.FadeMs != 3000 || line.Position != 7 || line.LED != 7 {
		t.Fatalf("decoded line = %+v", line)
	}
}

func TestReadRGBMk1DoesNotSendReadCommand(t *testing.T) {
	resp := []byte{1, 0, 0x10, 0x20, 0x30, 0, 0, 0, 0}
	fake := &fakeTransport{typ: DeviceMk1, responses: [][]byte{resp}}
	line, err := readRGB(fake, 0)
	if err != nil {
		t.Fatalf("readRGB returned error: %v", err)
	}
	if len(fake.sent) != 0 {
		t.Fatalf("mk1 read sent reports: % x", fake.sent)
	}
	if line.R != 0x10 || line.G != 0x20 || line.B != 0x30 {
		t.Fatalf("line = %+v", line)
	}
}

func TestFirmwareVersionDecodesASCIIAndRaw(t *testing.T) {
	tests := []struct {
		name string
		resp []byte
		want Version
	}{
		{name: "ascii", resp: []byte{1, 'v', 0, '2', '7', 0, 0, 0, 0}, want: Version{Major: 2, Minor: 7}},
		{name: "raw", resp: []byte{1, 'v', 0, 3, 1, 0, 0, 0, 0}, want: Version{Major: 3, Minor: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeTransport{responses: [][]byte{tt.resp}}
			got, err := readVersion(fake)
			if err != nil {
				t.Fatalf("readVersion returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("version = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMk3ReportSizes(t *testing.T) {
	if got := len(newMainReport()); got != 9 {
		t.Fatalf("main report len = %d, want 9", got)
	}
	if got := len(newMk3Report()); got != 61 {
		t.Fatalf("mk3 report len = %d, want 61", got)
	}
}

func TestValidateReportReadAllowsLibusbShortRead(t *testing.T) {
	for _, tt := range []struct {
		got  int
		want int
	}{
		{got: 8, want: 9},
		{got: 9, want: 9},
		{got: 60, want: 61},
		{got: 61, want: 61},
	} {
		if err := validateReportRead(tt.got, tt.want); err != nil {
			t.Fatalf("validateReportRead(%d, %d) returned error: %v", tt.got, tt.want, err)
		}
	}
	if err := validateReportRead(7, 9); err == nil {
		t.Fatal("validateReportRead(7, 9) returned nil error")
	}
}

func TestNewUSBContextRecoversPanic(t *testing.T) {
	old := newGousbContext
	newGousbContext = func() *gousb.Context {
		panic("libusb unavailable")
	}
	defer func() { newGousbContext = old }()

	ctx, err := newUSBContext()
	if err == nil {
		t.Fatal("newUSBContext returned nil error")
	}
	if ctx != nil {
		t.Fatalf("ctx = %v, want nil", ctx)
	}
}

func TestWriteNoteReport(t *testing.T) {
	fake := &fakeTransport{typ: DeviceMk3}
	err := writeNote(fake, 3, []byte("hello"))
	if err != nil {
		t.Fatalf("WriteNote returned error: %v", err)
	}
	report := fake.sent[0]
	if len(report) != mk3ReportLen {
		t.Fatalf("report len = %d, want %d", len(report), mk3ReportLen)
	}
	if report[0] != 2 || report[1] != 'F' || report[2] != 3 || string(report[3:8]) != "hello" {
		t.Fatalf("report = % x", report[:10])
	}
}

func TestSavePatternReport(t *testing.T) {
	fake := &fakeTransport{}
	if err := saveColorPattern(fake); err != nil {
		t.Fatalf("saveColorPattern returned error: %v", err)
	}
	want := []byte{1, 'W', 0xbe, 0xef, 0xca, 0xfe, 0, 0, 0}
	if !bytes.Equal(fake.sent[0], want) {
		t.Fatalf("report = % x, want % x", fake.sent[0], want)
	}
}

func TestParseRGB(t *testing.T) {
	tests := []struct {
		in   string
		want RGB
	}{
		{in: "#ff00aa", want: RGB{R: 0xff, G: 0x00, B: 0xaa}},
		{in: "0xff00aa", want: RGB{R: 0xff, G: 0x00, B: 0xaa}},
		{in: "255,0,170", want: RGB{R: 0xff, G: 0x00, B: 0xaa}},
		{in: "0xff,0,0xaa", want: RGB{R: 0xff, G: 0x00, B: 0xaa}},
	}
	for _, tt := range tests {
		got, err := ParseRGB(tt.in)
		if err != nil {
			t.Fatalf("ParseRGB(%q) returned error: %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("ParseRGB(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestParseSerialBytes(t *testing.T) {
	got, err := parseSerialBytes("30000001")
	if err != nil {
		t.Fatalf("parseSerialBytes returned error: %v", err)
	}
	want := [4]byte{0x30, 0x00, 0x00, 0x01}
	if got != want {
		t.Fatalf("serial bytes = % x, want % x", got, want)
	}
}

func TestParsePattern(t *testing.T) {
	got, err := ParsePattern("10,#ff00ff,0.1,0,#00ff00,0.25,2")
	if err != nil {
		t.Fatalf("ParsePattern returned error: %v", err)
	}
	if got.Repeats != 10 || len(got.Lines) != 2 {
		t.Fatalf("pattern = %+v", got)
	}
	if got.Lines[0].FadeMs != 100 || got.Lines[1].FadeMs != 250 || got.Lines[1].LED != 2 {
		t.Fatalf("lines = %+v", got.Lines)
	}
}

func TestOpenIDClassification(t *testing.T) {
	if !isHex("30000001") || isHex("not-hex!") {
		t.Fatalf("isHex classification failed")
	}
	if typ := typeFromSerial("40000001"); typ != DeviceMk4 {
		t.Fatalf("typeFromSerial mk4 = %s", typ)
	}
	if typ := typeFromSerial("30000001"); typ != DeviceMk3 {
		t.Fatalf("typeFromSerial mk3 = %s", typ)
	}
}

func TestOpenIDValueKind(t *testing.T) {
	tests := []struct {
		id        string
		wantKind  string
		wantValue uint64
	}{
		{id: "0", wantKind: "index", wantValue: 0},
		{id: "00000001", wantKind: "index", wantValue: 1},
		{id: "30000001", wantKind: "serial", wantValue: 0x30000001},
	}
	for _, tt := range tests {
		gotKind, gotValue, err := classifyOpenID(tt.id)
		if err != nil {
			t.Fatalf("classifyOpenID(%q) returned error: %v", tt.id, err)
		}
		if gotKind != tt.wantKind || gotValue != tt.wantValue {
			t.Fatalf("classifyOpenID(%q) = %s/%x, want %s/%x", tt.id, gotKind, gotValue, tt.wantKind, tt.wantValue)
		}
	}
}
