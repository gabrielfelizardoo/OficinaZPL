package server

import (
	"net"
	"reflect"
	"testing"
)

// Com VPN e máquina virtual, o QR não pode apontar para a interface errada: a rede da
// loja (IP privado, interface comum) vem primeiro; VPN, máquina virtual e ponto a ponto, por último.
func TestOrdenaIPv4(t *testing.T) {
	up := net.FlagUp | net.FlagMulticast
	p2p := net.FlagUp | net.FlagPointToPoint
	cases := []struct {
		nome string
		in   []ifaceIPv4
		want []string
	}{
		{
			nome: "rede da loja vem antes da VPN que o sistema listou primeiro",
			in: []ifaceIPv4{
				{"utun3", p2p, "10.8.0.2"},
				{"en0", up, "192.168.0.10"},
			},
			want: []string{"192.168.0.10", "10.8.0.2"},
		},
		{
			nome: "máquina virtual por nome vai para o fim, mesmo com IP privado",
			in: []ifaceIPv4{
				{"docker0", up, "172.17.0.1"},
				{"vEthernet (WSL)", up, "172.20.0.1"},
				{"Ethernet", up, "192.168.1.20"},
			},
			want: []string{"192.168.1.20", "172.17.0.1", "172.20.0.1"},
		},
		{
			nome: "ponto a ponto sem nome conhecido também fica por último",
			in: []ifaceIPv4{
				{"ppp0", up, "100.64.0.5"},
				{"en1", up, "203.0.113.7"},
				{"eth0", p2p, "192.168.5.5"},
				{"eth1", up, "10.0.0.9"},
			},
			want: []string{"10.0.0.9", "203.0.113.7", "100.64.0.5", "192.168.5.5"},
		},
		{
			nome: "Ethernet (VPN) no meio do nome conta como VPN",
			in: []ifaceIPv4{
				{"Ethernet 3 (VPN)", up, "10.2.0.4"},
				{"Wi-Fi", up, "172.16.3.3"},
			},
			want: []string{"172.16.3.3", "10.2.0.4"},
		},
		{
			nome: "dentro de cada grupo vale a ordem do sistema",
			in: []ifaceIPv4{
				{"en1", up, "192.168.1.2"},
				{"en0", up, "192.168.0.2"},
			},
			want: []string{"192.168.1.2", "192.168.0.2"},
		},
		{
			nome: "lista vazia devolve lista vazia",
			in:   nil,
			want: []string{},
		},
	}
	for _, c := range cases {
		if got := ordenaIPv4(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.nome, got, c.want)
		}
	}
}
