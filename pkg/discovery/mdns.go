package discovery

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

const (
	mdnsMulticastAddr = "224.0.0.251:5353"
	mdnsServiceType   = "_zothnet._tcp.local."
	dnsTypeA          = 1
	dnsTypePTR        = 12
	dnsTypeTXT        = 16
	dnsTypeSRV        = 33
	dnsClassIN        = 1
	dnsClassINFlush   = 0x8001
)

// MDNSService provides zero-dependency RFC 6762/6763 mDNS/DNS-SD discovery and
// announcement for _zothnet._tcp.local. so Linux/macOS/Windows desktops and
// Android NsdManager interoperate directly over local Wi-Fi.
type MDNSService struct {
	id         *identity.Identity
	port       int
	onDiscover func(req NearbyInjectRequest)
	ctx        context.Context
	cancel     context.CancelFunc
	mu         sync.Mutex
	conn       *net.UDPConn
}

// NewMDNSService initializes an mDNS responder & querier for _zothnet._tcp.local.
func NewMDNSService(id *identity.Identity, listenPort int, onDiscover func(req NearbyInjectRequest)) *MDNSService {
	if listenPort <= 0 {
		listenPort = DefaultBeaconPort
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &MDNSService{
		id:         id,
		port:       listenPort,
		onDiscover: onDiscover,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start joins 224.0.0.251:5353 (best-effort) and starts announcing/querying _zothnet._tcp.local.
func (s *MDNSService) Start() error {
	maddr, err := net.ResolveUDPAddr("udp4", mdnsMulticastAddr)
	if err != nil {
		return err
	}
	conn, err := net.ListenMulticastUDP("udp4", nil, maddr)
	if err != nil {
		// Fall back to ephemeral UDP socket for outbound queries/announcements only
		go s.announceLoop(maddr)
		return err
	}
	_ = conn.SetReadBuffer(65536)
	s.mu.Lock()
	s.conn = conn
	s.mu.Unlock()

	go s.readLoop(conn)
	go s.announceLoop(maddr)
	return nil
}

// Stop closes the mDNS listener and stops background announcements.
func (s *MDNSService) Stop() {
	s.cancel()
	s.mu.Lock()
	if s.conn != nil {
		_ = s.conn.Close()
		s.conn = nil
	}
	s.mu.Unlock()
}

// TriggerQuery sends an immediate mDNS PTR query and signed service announcement.
func (s *MDNSService) TriggerQuery() {
	maddr, err := net.ResolveUDPAddr("udp4", mdnsMulticastAddr)
	if err != nil {
		return
	}
	s.sendQueryAndAnnounce(maddr)
}

func (s *MDNSService) announceLoop(maddr *net.UDPAddr) {
	s.sendQueryAndAnnounce(maddr)
	ticker := time.NewTicker(12 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.sendQueryAndAnnounce(maddr)
		}
	}
}

func (s *MDNSService) sendQueryAndAnnounce(maddr *net.UDPAddr) {
	if s.id == nil {
		return
	}
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 1. Send PTR query for _zothnet._tcp.local.
	if q := buildMDNSQuery(mdnsServiceType); len(q) > 0 {
		_, _ = conn.WriteToUDP(q, maddr)
	}

	// 2. Announce our own freshly Ed25519-signed TXT + SRV + PTR + A records
	txt, err := SignPresenceTXT(s.id, s.port)
	if err != nil {
		return
	}
	localIP := firstLocalIPv4()
	if resp := buildMDNSAnnouncement(txt, localIP); len(resp) > 0 {
		_, _ = conn.WriteToUDP(resp, maddr)
	}
}

func (s *MDNSService) readLoop(conn *net.UDPConn) {
	buf := make([]byte, 4096)
	maddr, _ := net.ResolveUDPAddr("udp4", mdnsMulticastAddr)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			if s.ctx.Err() != nil {
				return
			}
			continue
		}
		if n < 12 {
			continue
		}
		pkt := buf[:n]
		flags := binary.BigEndian.Uint16(pkt[2:4])
		isResponse := (flags & 0x8000) != 0

		if !isResponse {
			// If another peer queried _zothnet._tcp.local., answer promptly
			if packetMentionsZothNet(pkt) && maddr != nil {
				go s.respondOnce(maddr)
			}
			continue
		}

		// Parse response TXT/SRV/A records for _zothnet._tcp.local.
		if !packetMentionsZothNet(pkt) {
			continue
		}
		req, ok := parseMDNSZothResponse(pkt, remote)
		if ok && s.onDiscover != nil {
			s.onDiscover(req)
		}
	}
}

func (s *MDNSService) respondOnce(maddr *net.UDPAddr) {
	if s.id == nil {
		return
	}
	txt, err := SignPresenceTXT(s.id, s.port)
	if err != nil {
		return
	}
	resp := buildMDNSAnnouncement(txt, firstLocalIPv4())
	if len(resp) == 0 {
		return
	}
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return
	}
	defer conn.Close()
	_, _ = conn.WriteToUDP(resp, maddr)
}

func packetMentionsZothNet(pkt []byte) bool {
	return bytes.Contains(bytes.ToLower(pkt), []byte("_zothnet"))
}

func encodeDNSName(name string) []byte {
	var buf bytes.Buffer
	trimmed := strings.TrimSuffix(strings.TrimSpace(name), ".")
	if trimmed == "" {
		buf.WriteByte(0)
		return buf.Bytes()
	}
	for _, label := range strings.Split(trimmed, ".") {
		if len(label) == 0 || len(label) > 63 {
			continue
		}
		buf.WriteByte(byte(len(label)))
		buf.WriteString(label)
	}
	buf.WriteByte(0)
	return buf.Bytes()
}

func buildMDNSQuery(service string) []byte {
	var buf bytes.Buffer
	// Header: ID=0, Flags=0 (standard query), QDCOUNT=1
	buf.Write([]byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	buf.Write(encodeDNSName(service))
	_ = binary.Write(&buf, binary.BigEndian, uint16(dnsTypePTR))
	_ = binary.Write(&buf, binary.BigEndian, uint16(dnsClassIN))
	return buf.Bytes()
}

func buildMDNSAnnouncement(txt *PresenceTXT, ip net.IP) []byte {
	if txt == nil {
		return nil
	}
	fpShort := txt.Fingerprint
	if len(fpShort) > 8 {
		fpShort = fpShort[:8]
	}
	instanceName := fmt.Sprintf("zoth-%s.%s", fpShort, mdnsServiceType)
	hostName := fmt.Sprintf("zoth-%s.local.", fpShort)

	var anCount uint16 = 3 // PTR + SRV + TXT
	hasA := ip != nil && ip.To4() != nil
	if hasA {
		anCount = 4
	}

	var buf bytes.Buffer
	// Header: ID=0, Flags=0x8400 (QR=1, AA=1), ANCOUNT
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0x8400))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, anCount)
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))

	writeRR := func(name string, rrType uint16, class uint16, ttl uint32, rdata []byte) {
		buf.Write(encodeDNSName(name))
		_ = binary.Write(&buf, binary.BigEndian, rrType)
		_ = binary.Write(&buf, binary.BigEndian, class)
		_ = binary.Write(&buf, binary.BigEndian, ttl)
		_ = binary.Write(&buf, binary.BigEndian, uint16(len(rdata)))
		buf.Write(rdata)
	}

	// 1. PTR: _zothnet._tcp.local. -> instanceName
	writeRR(mdnsServiceType, dnsTypePTR, dnsClassIN, 120, encodeDNSName(instanceName))

	// 2. SRV: instanceName -> priority=0 weight=0 port hostName
	var srv bytes.Buffer
	_ = binary.Write(&srv, binary.BigEndian, uint16(0))
	_ = binary.Write(&srv, binary.BigEndian, uint16(0))
	_ = binary.Write(&srv, binary.BigEndian, uint16(txt.Port))
	srv.Write(encodeDNSName(hostName))
	writeRR(instanceName, dnsTypeSRV, dnsClassINFlush, 120, srv.Bytes())

	// 3. TXT: instanceName -> length-prefixed key=value strings
	var txtData bytes.Buffer
	for _, k := range []string{"v", "id", "sp", "fp", "a", "p", "ts", "n", "sig"} {
		v := txt.ToMap()[k]
		entry := k + "=" + v
		if len(entry) > 255 {
			continue
		}
		txtData.WriteByte(byte(len(entry)))
		txtData.WriteString(entry)
	}
	writeRR(instanceName, dnsTypeTXT, dnsClassINFlush, 120, txtData.Bytes())

	// 4. A record
	if hasA {
		writeRR(hostName, dnsTypeA, dnsClassINFlush, 120, ip.To4())
	}

	return buf.Bytes()
}

func readDNSName(pkt []byte, offset int) (string, int, bool) {
	var labels []string
	jumped := false
	origNext := offset
	visited := 0

	for offset < len(pkt) && visited < 64 {
		visited++
		length := int(pkt[offset])
		if length == 0 {
			if !jumped {
				origNext = offset + 1
			}
			return strings.Join(labels, ".") + ".", origNext, true
		}
		if (length & 0xC0) == 0xC0 {
			if offset+1 >= len(pkt) {
				return "", 0, false
			}
			ptr := int(binary.BigEndian.Uint16(pkt[offset:offset+2]) & 0x3FFF)
			if !jumped {
				origNext = offset + 2
				jumped = true
			}
			offset = ptr
			continue
		}
		offset++
		if offset+length > len(pkt) {
			return "", 0, false
		}
		labels = append(labels, string(pkt[offset:offset+length]))
		offset += length
	}
	return "", 0, false
}

func parseMDNSZothResponse(pkt []byte, remote *net.UDPAddr) (NearbyInjectRequest, bool) {
	if len(pkt) < 12 {
		return NearbyInjectRequest{}, false
	}
	qdCount := int(binary.BigEndian.Uint16(pkt[4:6]))
	anCount := int(binary.BigEndian.Uint16(pkt[6:8]))
	nsCount := int(binary.BigEndian.Uint16(pkt[8:10]))
	arCount := int(binary.BigEndian.Uint16(pkt[10:12]))

	offset := 12
	for i := 0; i < qdCount; i++ {
		_, next, ok := readDNSName(pkt, offset)
		if !ok || next+4 > len(pkt) {
			return NearbyInjectRequest{}, false
		}
		offset = next + 4
	}

	txtMap := make(map[string]string)
	var srvPort int
	var aIP string
	totalRRs := anCount + nsCount + arCount

	for i := 0; i < totalRRs; i++ {
		name, next, ok := readDNSName(pkt, offset)
		if !ok || next+10 > len(pkt) {
			break
		}
		rrType := binary.BigEndian.Uint16(pkt[next : next+2])
		rdLen := int(binary.BigEndian.Uint16(pkt[next+8 : next+10]))
		rdataStart := next + 10
		rdataEnd := rdataStart + rdLen
		if rdataEnd > len(pkt) {
			break
		}
		rdata := pkt[rdataStart:rdataEnd]
		nameLower := strings.ToLower(name)

		switch rrType {
		case dnsTypeTXT:
			if strings.Contains(nameLower, "_zothnet._tcp") {
				pos := 0
				for pos < len(rdata) {
					l := int(rdata[pos])
					pos++
					if pos+l > len(rdata) {
						break
					}
					entry := string(rdata[pos : pos+l])
					pos += l
					if eq := strings.IndexByte(entry, '='); eq > 0 {
						txtMap[entry[:eq]] = entry[eq+1:]
					}
				}
			}
		case dnsTypeSRV:
			if strings.Contains(nameLower, "_zothnet._tcp") && len(rdata) >= 6 {
				srvPort = int(binary.BigEndian.Uint16(rdata[4:6]))
			}
		case dnsTypeA:
			if len(rdata) == 4 {
				aIP = net.IP(rdata).String()
			}
		}
		offset = rdataEnd
	}

	if len(txtMap) == 0 {
		return NearbyInjectRequest{}, false
	}

	txt := PresenceTXTFromMap(txtMap)
	if txt == nil || txt.BoxPubHex == "" {
		return NearbyInjectRequest{}, false
	}
	ip := aIP
	if ip == "" && remote != nil && remote.IP != nil {
		ip = remote.IP.String()
	}
	port := txt.Port
	if port <= 0 {
		port = srvPort
	}
	if port <= 0 {
		port = DefaultBeaconPort
	}

	return NearbyInjectRequest{
		BoxPubHex:       txt.BoxPubHex,
		SignPubHex:      txt.SignPubHex,
		Fingerprint:     txt.Fingerprint,
		Alias:           txt.Alias,
		IP:              ip,
		Port:            port,
		Transport:       TransportMDNS,
		BeaconVersion:   txt.Version,
		BeaconTimestamp: txt.Timestamp,
		BeaconNonce:     txt.Nonce,
		BeaconSignature: txt.Signature,
	}, true
}

func firstLocalIPv4() net.IP {
	return FirstLocalIPv4()
}
