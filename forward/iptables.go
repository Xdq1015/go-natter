package forward

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

type IptablesForward struct {
	network     string
	localPort   uint16
	dnatArgs    []string
	forwardArgs []string
	snatArgs    []string
}

func NewIptablesForward(network string, localPort uint16) *IptablesForward {
	return &IptablesForward{network: network, localPort: localPort}
}

func (i *IptablesForward) Run(ctx context.Context, address <-chan string) error {
	for {
		select {
		case <-ctx.Done():
			args := [3][]string{i.dnatArgs, i.forwardArgs, i.snatArgs}
			for _, args := range args {
				if len(args) != 0 {
					err := i.deleteRules(ctx, args)
					if err != nil {
						return err
					}
				}
			}
			return nil
		case addr := <-address:
			err := i.addRules(ctx, addr)
			if err != nil {
				return err
			}
		}
	}
}

func (i *IptablesForward) addRules(ctx context.Context, address string) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("parse target address failed: %w", err)
	}

	if i.network != "tcp" && i.network != "udp" {
		return fmt.Errorf("unsupported network: %s", i.network)
	}

	bindPort := strconv.Itoa(int(i.localPort))
	targetIP := ap.Addr().String()
	targetPort := strconv.Itoa(int(ap.Port()))
	localIP, err := getInterfaceIPv4("eth0")
	if err != nil {
		return fmt.Errorf("can't get local IP: %w", err)
	}

	slog.Info("add iptables rules", "bindPort", bindPort, "targetIP", targetIP, "targetPort", targetPort)

	// 1. DNAT: PREROUTING
	i.dnatArgs = []string{
		"-t", "nat",
		"-A", "PREROUTING",
		"-p", i.network,
		"--dport", bindPort,
		"-j", "DNAT",
		"--to-destination", net.JoinHostPort(
			targetIP, targetPort,
		),
	}
	if err := ensureRule(ctx, i.dnatArgs); err != nil {
		return err
	}

	// 2. 允许转发到目标服务
	i.forwardArgs = []string{
		"-A", "FORWARD",
		"-p", i.network,
		"-d", targetIP,
		"--dport", targetPort,
		"-m", "conntrack",
		"--ctstate", "NEW,ESTABLISHED",
		"-j", "ACCEPT",
	}
	if err := ensureRule(ctx, i.dnatArgs); err != nil {
		return err
	}

	snatIP := localIP.To4()
	if snatIP == nil {
		return fmt.Errorf("invalid SNAT IPv4")
	}

	i.snatArgs = []string{
		"-t", "nat",
		"-A", "POSTROUTING",
		"-p", i.network,
		"-d", targetIP,
		"--dport", targetPort,
		"-j", "SNAT",
		"--to-source", snatIP.String(),
	}
	if err := ensureRule(ctx, i.snatArgs); err != nil {
		return err
	}

	return nil
}

func (i *IptablesForward) deleteRules(ctx context.Context, args []string) error {
	args = append([]string(nil), args...)
	for i, arg := range args {
		if arg == "-A" {
			args[i] = "-D"
			return execCmd(ctx, args...)
		}
	}
	return fmt.Errorf("missing -A")
}

// 确保规则存在，避免重复添加。
func ensureRule(ctx context.Context, args []string) error {
	checkArgs := append([]string(nil), args...)
	checkArgs[0] = "-C"

	if err := execCmd(ctx, checkArgs...); err == nil {
		return nil
	}

	addArgs := append([]string(nil), args...)
	addArgs[0] = "-A"

	return execCmd(ctx, addArgs...)
}

func execCmd(ctx context.Context, args ...string) error {
	// -w 5：等待 iptables 锁，最多等待 5 秒
	args = append([]string{"-w", "5"}, args...)

	// cmd := exec.CommandContext(ctx, "iptables", args...)
	// output, err := cmd.CombinedOutput()
	// if err != nil {
	// 	return fmt.Errorf("iptables %v: %w: %s",
	// 		args, err, output)
	// }
	println(strings.Join(args, " "))
	return nil
}

func getInterfaceIPv4(name string) (net.IP, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return nil, err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		ip := ipNet.IP.To4()
		if ip != nil {
			return ip, nil
		}
	}

	return nil, fmt.Errorf("interface %s has no IPv4 address", name)
}
