package onion

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"sync"
	"time"
)

// Guard enforces strict protocol conformity, anti-replay, and anti-abuse policies
type Guard struct {
	mu             sync.RWMutex
	replayCache    map[string]time.Time
	bannedIPs      map[string]time.Time
	rateLimits     map[string]*rateBucket
	fileRateLimits map[string]*rateBucket
	maxPacketsSec  int
	stopCh         chan struct{}
	stopOnce       sync.Once
}

type rateBucket struct {
	tokens    int
	lastCheck time.Time
}

// NewGuard creates a new protocol security guard with default rate limits
func NewGuard() *Guard {
	return NewGuardWithRate(60)
}

// NewGuardWithRate creates a new protocol security guard with a specified packet rate limit
func NewGuardWithRate(maxPacketsSec int) *Guard {
	if maxPacketsSec <= 0 {
		maxPacketsSec = 60
	}
	g := &Guard{
		replayCache:    make(map[string]time.Time),
		bannedIPs:      make(map[string]time.Time),
		rateLimits:     make(map[string]*rateBucket),
		fileRateLimits: make(map[string]*rateBucket),
		maxPacketsSec:  maxPacketsSec,
		stopCh:         make(chan struct{}),
	}
	// Background cleanup of expired replay cache and bans
	go g.cleanupLoop()
	return g
}

// Close stops the guard's background cleanup goroutine.
func (g *Guard) Close() {
	if g == nil {
		return
	}
	g.stopOnce.Do(func() {
		close(g.stopCh)
	})
}

// ValidateInbound checks if a remote address is allowed and packet is not a replay
func (g *Guard) ValidateInbound(remoteAddr *net.UDPAddr, frame RawPacket) bool {
	if remoteAddr == nil {
		return false
	}
	ipStr := remoteAddr.IP.String()

	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now()

	// 1. Check if IP is currently banned
	if until, banned := g.bannedIPs[ipStr]; banned {
		if now.Before(until) {
			return false // Dropped immediately
		}
		delete(g.bannedIPs, ipStr)
	}

	// 2. Token Bucket Rate Limiting (Anti-Flood)
	// Encrypted TypeFileChunk (0x0B) transfers up to 4 MiB (~4,096 frames) use a dedicated
	// high-throughput burst bucket so legitimate file drops never trip the control-plane limit.
	if frame[4] == TypeFileChunk {
		fileMax := g.maxPacketsSec * 80
		if fileMax < 5000 {
			fileMax = 5000
		}
		fb, exists := g.fileRateLimits[ipStr]
		if !exists {
			fb = &rateBucket{tokens: fileMax, lastCheck: now}
			g.fileRateLimits[ipStr] = fb
		} else {
			elapsed := now.Sub(fb.lastCheck).Seconds()
			fb.tokens += int(elapsed * float64(fileMax))
			if fb.tokens > fileMax {
				fb.tokens = fileMax
			}
			fb.lastCheck = now
		}
		if fb.tokens <= 0 {
			return false
		}
		fb.tokens--
	} else {
		bucket, exists := g.rateLimits[ipStr]
		if !exists {
			bucket = &rateBucket{tokens: g.maxPacketsSec, lastCheck: now}
			g.rateLimits[ipStr] = bucket
		} else {
			elapsed := now.Sub(bucket.lastCheck).Seconds()
			bucket.tokens += int(elapsed * float64(g.maxPacketsSec))
			if bucket.tokens > g.maxPacketsSec {
				bucket.tokens = g.maxPacketsSec
			}
			bucket.lastCheck = now
		}

		if bucket.tokens <= 0 {
			// Rate limit violated, trigger temporary 60-second backoff
			g.bannedIPs[ipStr] = now.Add(60 * time.Second)
			return false
		}
		bucket.tokens--
	}

	// 3. Replay Protection: compute hash of frame
	sum := sha256.Sum256(frame[:])
	hashStr := hex.EncodeToString(sum[:16])

	if _, seen := g.replayCache[hashStr]; seen {
		return false // Replay attack detected and dropped
	}
	g.replayCache[hashStr] = now

	return true
}

// PenalizePeer bans a misbehaving or non-conforming peer for a given duration
func (g *Guard) PenalizePeer(remoteAddr *net.UDPAddr, duration time.Duration) {
	if remoteAddr == nil {
		return
	}
	ipStr := remoteAddr.IP.String()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.bannedIPs[ipStr] = time.Now().Add(duration)
}

func (g *Guard) cleanupLoop() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-g.stopCh:
			return
		case <-ticker.C:
			g.mu.Lock()
			now := time.Now()
			// Clean replay cache entries older than 5 minutes
			cutoff := now.Add(-5 * time.Minute)
			for k, t := range g.replayCache {
				if t.Before(cutoff) {
					delete(g.replayCache, k)
				}
			}
			// Clean expired bans
			for ip, until := range g.bannedIPs {
				if now.After(until) {
					delete(g.bannedIPs, ip)
				}
			}
			g.mu.Unlock()
		}
	}
}
