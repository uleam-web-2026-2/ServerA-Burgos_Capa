package config

import (
	"net/netip"
	"testing"
)

func TestParseTrustedProxiesAceptaDireccionesYCIDR(t *testing.T) {
	proxies, err := parseTrustedProxies(" 10.0.0.4, 2001:db8::/32 ")
	if err != nil {
		t.Fatal(err)
	}
	if len(proxies) != 2 || !proxies[0].Contains(netip.MustParseAddr("10.0.0.4")) ||
		!proxies[1].Contains(netip.MustParseAddr("2001:db8::10")) {
		t.Fatalf("lista de proxies inesperada: %v", proxies)
	}
}

func TestParseTrustedProxiesRechazaEntradaInvalida(t *testing.T) {
	if _, err := parseTrustedProxies("proxy-no-valido"); err == nil {
		t.Fatal("se esperaba error para una IP/CIDR inválida")
	}
	if _, err := parseTrustedProxies("0.0.0.0/0"); err == nil {
		t.Fatal("no se debe aceptar un proxy de confianza que abarque todas las direcciones")
	}
}

func TestPuertoDesdeEntornoPrefierePuertoYAdmitePortDePlataforma(t *testing.T) {
	t.Setenv("PUERTO", "")
	t.Setenv("PORT", "9000")
	if puerto := puertoDesdeEntorno(); puerto != "9000" {
		t.Fatalf("se esperaba usar PORT, llegó %q", puerto)
	}

	t.Setenv("PUERTO", "8088")
	if puerto := puertoDesdeEntorno(); puerto != "8088" {
		t.Fatalf("PUERTO debe tener prioridad, llegó %q", puerto)
	}
}

func TestValidarClaveFirmaExigeSecretoLargo(t *testing.T) {
	if err := validarClaveFirma("corta"); err == nil {
		t.Fatal("se esperaba rechazar una clave de firma corta")
	}
	if err := validarClaveFirma("0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatalf("no se esperaba error para una clave de 32 bytes: %v", err)
	}
}
