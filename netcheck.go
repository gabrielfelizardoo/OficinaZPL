package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Uma impressora de rede recebe as etiquetas como estão, com nome, endereço e CPF dos
// clientes. Cadastrar uma fora da rede local manda tudo isso pela internet; por isso o
// app pergunta numa janela do sistema (que a página do app não consegue responder sozinha).

// netAddress separa a porta de um endereço digitado (192.168.0.50:9100, [::1]:9100). A porta
// do endereço vale só se o campo porta estiver em 0 (em branco) ou em 9100, o padrão; com
// outra porta no campo, ela ganha. "http://" na frente é recusado com uma explicação.
func netAddress(host string, port int) (string, int, error) {
	host = strings.TrimSpace(host)
	if low := strings.ToLower(host); strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		return "", 0, errors.New("tire o http:// do endereço: digite só o IP ou o nome da impressora")
	}
	h, p, err := net.SplitHostPort(host)
	if err != nil {
		return host, port, nil // sem porta, ou IPv6 sem colchetes: fica como está
	}
	n, convErr := strconv.Atoi(p)
	if convErr != nil || n < 1 || n > 65535 {
		return "", 0, fmt.Errorf("porta inválida no endereço: %q", p)
	}
	if port == 0 || port == 9100 {
		port = n
	}
	return h, port, nil
}

// lookupHost é trocado nos testes.
var lookupHost = func(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// localAddr diz se o endereço é da rede local (ou deste computador).
func localAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
}

// outsideLAN devolve os endereços de fora da rede local que o host tem ("" = todos locais).
// Um nome que não resolve conta como de fora: não dá para saber para onde vai.
func outsideLAN(host string) (string, error) {
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if ip, err := netip.ParseAddr(host); err == nil {
		if localAddr(ip) {
			return "", nil
		}
		return ip.String(), nil
	}
	if host == "" || strings.ContainsAny(host, " /\\@?#") {
		return "", fmt.Errorf("endereço inválido: %q", host)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := lookupHost(ctx, host)
	if err != nil || len(ips) == 0 {
		return host + " (não encontrei esse nome na rede)", nil
	}
	var out []string
	for _, ip := range ips {
		if !localAddr(ip) {
			out = append(out, ip.String())
		}
	}
	return strings.Join(out, ", "), nil
}

// confirmNative pergunta numa janela do sistema. Sem janela (testes), a resposta é não.
var confirmNative = func(a *App, title, msg string) bool {
	if a.ctx == nil {
		return false
	}
	r, err := wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
		Type: wruntime.QuestionDialog, Title: title, Message: msg,
		Buttons: []string{"Cadastrar mesmo assim", "Cancelar"}, DefaultButton: "Cancelar", CancelButton: "Cancelar",
	})
	return err == nil && (r == "Cadastrar mesmo assim" || r == "Yes")
}
