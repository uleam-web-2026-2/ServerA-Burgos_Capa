package main

import (
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestIPSolicitanteNoConfiaEnXForwardedForSinProxyConfiable(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "203.0.113.8:443"
	req.Header.Set("X-Forwarded-For", "192.0.2.77")

	if ip := ipSolicitante(req, nil); ip != "203.0.113.8" {
		t.Fatalf("se usó una cabecera no confiable: %q", ip)
	}
}

func TestDireccionRemotaAceptaIPSinPuerto(t *testing.T) {
	if ip := direccionRemota("203.0.113.8").String(); ip != "203.0.113.8" {
		t.Fatalf("IP remota inesperada: %q", ip)
	}
}

func TestIPSolicitanteRecorreCadenaDeProxiesConfiables(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.5:443"
	req.Header.Set("X-Forwarded-For", "192.0.2.77, 10.1.0.9")
	proxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

	if ip := ipSolicitante(req, proxies); ip != "192.0.2.77" {
		t.Fatalf("IP de cliente inesperada: %q", ip)
	}
}
