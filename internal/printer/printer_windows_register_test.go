//go:build windows

package printer

import (
	"strings"
	"testing"
)

func TestParseRawEndpoint(t *testing.T) {
	cases := []struct {
		in       string
		wantHost string
		wantPort int
		wantOK   bool
	}{
		{"socket://172.16.0.161:19101", "172.16.0.161", 19101, true},
		{"172.16.0.161:19101", "172.16.0.161", 19101, true},
		{"host:9100", "host", 9100, true},
		{"172.16.0.161", "", 0, false},
		{"http://172.16.0.161:19100/printers/x", "", 0, false},
		{`\\srv\share`, "", 0, false},
		{"", "", 0, false},
	}
	for _, c := range cases {
		host, port, ok := parseRawEndpoint(c.in)
		if ok != c.wantOK || (ok && (host != c.wantHost || port != c.wantPort)) {
			t.Errorf("parseRawEndpoint(%q) = (%q,%d,%v), want (%q,%d,%v)", c.in, host, port, ok, c.wantHost, c.wantPort, c.wantOK)
		}
	}
}

func TestLooksIPP(t *testing.T) {
	yes := []string{"http://a:631/printers/x", "ipp://a/printers/x", "https://a/ipp/print", "IPPS://a"}
	for _, s := range yes {
		if !looksIPP(s) {
			t.Errorf("looksIPP(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"socket://a:9100", `\\a\b`, "a:9100", ""} {
		if looksIPP(s) {
			t.Errorf("looksIPP(%q) = true, want false", s)
		}
	}
}

func TestRawPortName(t *testing.T) {
	if got := rawPortName("172.16.0.161", 19101); got != "RSC_172_16_0_161_19101" {
		t.Errorf("rawPortName = %q", got)
	}
}

func TestPSRawScript(t *testing.T) {
	script := psRawScript("EPSON_L3210", "EPSON L3210 Series", "172.16.0.161", 19101)
	for _, want := range []string{
		"$win7=",
		"prnport.vbs",
		"prnmngr.vbs",
		"Add-PrinterPort",
		"-PrinterHostAddress '172.16.0.161'",
		"-PortNumber 19101",
		"-Name 'EPSON_L3210'",
		"-DriverName 'EPSON L3210 Series'",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("psRawScript missing %q\nscript:\n%s", want, script)
		}
	}
}

func TestPSConnectionScript(t *testing.T) {
	script := psConnectionScript(`\\SERVER\Share`)
	for _, want := range []string{
		"$win7=",
		"AddWindowsPrinterConnection",
		"Add-Printer",
		"-ConnectionName '\\\\SERVER\\Share'",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("psConnectionScript missing %q\nscript:\n%s", want, script)
		}
	}
}

func TestUncHost(t *testing.T) {
	cases := map[string]string{
		`\\MacBook-Pro-3.local\RSC-x`: "MacBook-Pro-3.local",
		`\\10.0.0.5\share`:            "10.0.0.5",
		`\\host`:                      "host",
		"":                            "",
	}
	for in, want := range cases {
		if got := uncHost(in); got != want {
			t.Errorf("uncHost(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReplaceUNCHost(t *testing.T) {
	cases := []struct{ in, host, want string }{
		{`\\DESKTOP-A78JCUG\RSC-Nitro PDF Creator`, "172.16.0.50", `\\172.16.0.50\RSC-Nitro PDF Creator`},
		{`\\host\share`, "10.0.0.1", `\\10.0.0.1\share`},
		{`\\host`, "10.0.0.1", `\\10.0.0.1`},
	}
	for _, c := range cases {
		if got := replaceUNCHost(c.in, c.host); got != c.want {
			t.Errorf("replaceUNCHost(%q, %q) = %q, want %q", c.in, c.host, got, c.want)
		}
	}
}

func TestPSSmbConnectScript(t *testing.T) {
	url := `\\MacBook-Pro-3.local\RSC-DESKTOP-EPSON`
	withCred := psSmbConnectScript("MacBook-Pro-3.local-RSC-DESKTOP-EPSON", url, true)
	for _, want := range []string{
		"GetHostAddresses",
		"BeginConnect($smbHost,445",
		"New-SmbMapping",
		"net use",
		"$env:RSC_SMB_USER",
		"Add-Printer -ConnectionName '\\\\MacBook-Pro-3.local\\RSC-DESKTOP-EPSON'",
		"Rename-Printer",
		"$target='MacBook-Pro-3.local-RSC-DESKTOP-EPSON'",
	} {
		if !strings.Contains(withCred, want) {
			t.Errorf("psSmbConnectScript(cred) missing %q\nscript:\n%s", want, withCred)
		}
	}

	noCred := psSmbConnectScript("Printer", url, false)
	if strings.Contains(noCred, "New-SmbMapping") {
		t.Errorf("psSmbConnectScript tanpa kredensial seharusnya tidak memuat New-SmbMapping:\n%s", noCred)
	}
}

// TestPSSmbAdvisory memastikan kegagalan resolve/probe hanya mengumpulkan hint
// (tidak throw) sehingga Add-Printer tetap dicoba.
func TestPSSmbAdvisory(t *testing.T) {
	script := psSmbConnectScript("Printer", `\\DESKTOP-A78JCUG\RSC-x`, true)
	for _, want := range []string{
		"$rscHint=''",
		`catch { $rscHint += "host $smbHost tidak bisa di-resolve`,
		`catch { $rscHint += "port SMB 445 tidak terjangkau`,
		"throw ($rscHint + $_.Exception.Message)",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("psSmbConnectScript advisory missing %q\nscript:\n%s", want, script)
		}
	}
	if strings.Contains(script, `catch { throw "host`) {
		t.Errorf("resolve seharusnya tidak fatal lagi:\n%s", script)
	}
}
