package tts

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/websocket"
)

const (
	// DefaultVoice is a Japanese neural voice available in Edge's read-aloud
	// service. The protocol constants below mirror the current edge-tts client.
	DefaultVoice = "ja-JP-NanamiNeural"
	OutputFormat = "audio-24khz-48kbitrate-mono-mp3"

	edgeEndpoint       = "wss://speech.platform.bing.com/consumer/speech/synthesize/readaloud/edge/v1"
	trustedClientToken = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"
	chromiumVersion    = "143.0.3650.75"
	chromiumMajor      = "143"
	secMSGECVersion    = "2-" + chromiumVersion
	edgeOrigin         = "chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold"
)

// Edge synthesizes speech through Microsoft Edge's read-aloud WebSocket. It
// has no persistent connection and no startup side effects.
type Edge struct {
	Voice string
	Rate  string
	Pitch string
	Now   func() time.Time
}

// NewEdge returns a Japanese Edge TTS client with neutral rate and pitch.
func NewEdge() *Edge {
	return &Edge{Voice: DefaultVoice, Rate: "+0%", Pitch: "+0Hz", Now: time.Now}
}

func (e *Edge) Name() string { return "edge" }

func (e *Edge) CacheIdentity() string {
	voice := e.Voice
	if voice == "" {
		voice = DefaultVoice
	}
	return "edge:" + voice
}

func (e *Edge) Synthesize(ctx context.Context, text string) ([]byte, error) {
	text, err := Normalize(text)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	now := time.Now
	if e.Now != nil {
		now = e.Now
	}
	connID, err := randomID()
	if err != nil {
		return nil, fmt.Errorf("tts: connection id: %w", err)
	}
	muid, err := randomMUID()
	if err != nil {
		return nil, fmt.Errorf("tts: request id: %w", err)
	}

	endpoint, err := url.Parse(edgeEndpoint)
	if err != nil {
		return nil, fmt.Errorf("tts: endpoint: %w", err)
	}
	q := endpoint.Query()
	q.Set("TrustedClientToken", trustedClientToken)
	q.Set("ConnectionId", connID)
	q.Set("Sec-MS-GEC", secMSGEC(now()))
	q.Set("Sec-MS-GEC-Version", secMSGECVersion)
	endpoint.RawQuery = q.Encode()

	origin, _ := url.Parse(edgeOrigin)
	header := make(http.Header)
	header.Set("Pragma", "no-cache")
	header.Set("Cache-Control", "no-cache")
	header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/"+chromiumMajor+".0.0.0 Safari/537.36 Edg/"+chromiumMajor+".0.0.0")
	header.Set("Accept-Language", "en-US,en;q=0.9")
	header.Set("Cookie", "muid="+muid+";")

	ws, err := (&websocket.Config{
		Location:  endpoint,
		Origin:    origin,
		Version:   websocket.ProtocolVersionHybi13,
		Header:    header,
		Dialer:    &net.Dialer{Timeout: 10 * time.Second},
		TlsConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}).DialContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("tts: connect: %w", err)
	}
	defer ws.Close()
	ws.MaxPayloadBytes = 4 << 20

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			_ = ws.Close()
		case <-stop:
		}
	}()

	_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := websocket.Message.Send(ws, edgeSpeechConfig()); err != nil {
		return nil, fmt.Errorf("tts: config request: %w", err)
	}
	ssml := edgeSSML(e, text)
	if err := websocket.Message.Send(ws, edgeSSMLHeaders(connID, now(), ssml)); err != nil {
		return nil, fmt.Errorf("tts: speech request: %w", err)
	}

	var audio bytes.Buffer
	sawEnd := false
	for {
		_ = ws.SetReadDeadline(time.Now().Add(30 * time.Second))
		var frame wsFrame
		if err := edgeFrameCodec.Receive(ws, &frame); err != nil {
			if errors.Is(err, io.EOF) {
				if sawEnd {
					break
				}
				return nil, errors.New("tts: speech service closed before it finished")
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("tts: receive: %w", err)
		}
		switch frame.kind {
		case websocket.TextFrame:
			if messagePath(frame.data) == "turn.end" {
				sawEnd = true
			}
		case websocket.BinaryFrame:
			part, ok := audioPart(frame.data)
			if !ok {
				return nil, errors.New("tts: malformed audio frame")
			}
			if len(part) > 0 {
				if audio.Len()+len(part) > maxAudioBytes {
					return nil, errors.New("tts: speech response is too large")
				}
				_, _ = audio.Write(part)
			}
		}
		if sawEnd {
			break
		}
	}
	data := audio.Bytes()
	if len(data) == 0 {
		return nil, errors.New("tts: speech service returned no audio")
	}
	if !looksLikeMP3(data) {
		return nil, errors.New("tts: speech service returned no MP3 audio")
	}
	return data, nil
}

type wsFrame struct {
	kind byte
	data []byte
}

var edgeFrameCodec = websocket.Codec{
	Unmarshal: func(data []byte, kind byte, v any) error {
		frame := v.(*wsFrame)
		frame.kind = kind
		frame.data = append(frame.data[:0], data...)
		return nil
	},
}

func edgeSpeechConfig() string {
	return "X-Timestamp:" + edgeTimestamp(time.Now()) + "\r\n" +
		"Content-Type:application/json; charset=utf-8\r\n" +
		"Path:speech.config\r\n\r\n" +
		`{"context":{"synthesis":{"audio":{"metadataoptions":{"sentenceBoundaryEnabled":"false","wordBoundaryEnabled":"false"},"outputFormat":"` + OutputFormat + `"}}}}` +
		"\r\n"
}

func edgeSSMLHeaders(requestID string, now time.Time, ssml string) string {
	return "X-RequestId:" + requestID + "\r\n" +
		"Content-Type:application/ssml+xml\r\n" +
		"X-Timestamp:" + edgeTimestamp(now) + "Z\r\n" +
		"Path:ssml\r\n\r\n" + ssml
}

func edgeSSML(e *Edge, text string) string {
	voice := e.Voice
	if voice == "" {
		voice = DefaultVoice
	}
	rate := e.Rate
	if rate == "" {
		rate = "+0%"
	}
	pitch := e.Pitch
	if pitch == "" {
		pitch = "+0Hz"
	}
	return "<speak version='1.0' xmlns='http://www.w3.org/2001/10/synthesis' xml:lang='ja-JP'>" +
		"<voice name='" + xmlText(voice) + "'>" +
		"<prosody pitch='" + xmlText(pitch) + "' rate='" + xmlText(rate) + "' volume='+0%'>" +
		xmlText(text) +
		"</prosody></voice></speak>"
}

func edgeTimestamp(t time.Time) string {
	return t.UTC().Format("Mon Jan 02 2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
}

func xmlText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;", `"`, "&quot;").Replace(s)
}

func messagePath(data []byte) string {
	i := bytes.Index(data, []byte("\r\n\r\n"))
	if i < 0 {
		i = len(data)
	}
	for _, line := range bytes.Split(data[:i], []byte("\r\n")) {
		if key, value, ok := bytes.Cut(line, []byte(":")); ok &&
			strings.EqualFold(string(key), "Path") {
			return strings.TrimSpace(string(value))
		}
	}
	return ""
}

func audioPart(data []byte) ([]byte, bool) {
	if len(data) < 4 {
		return nil, false
	}
	headerLen := int(binary.BigEndian.Uint16(data[:2]))
	if headerLen > 0 && 2+headerLen <= len(data) {
		header := data[2 : 2+headerLen]
		if bytes.Contains(header, []byte("Path:audio")) {
			part := data[2+headerLen:]
			part = bytes.TrimPrefix(part, []byte("\r\n"))
			return part, true
		}
	}
	// Some edge-tts protocol revisions count the two-byte prefix in the
	// declared length. Accepting that shape costs little and makes upgrades
	// across service revisions less brittle.
	if headerLen >= 2 && headerLen <= len(data) {
		header := data[2:headerLen]
		if bytes.Contains(header, []byte("Path:audio")) {
			part := data[headerLen:]
			part = bytes.TrimPrefix(part, []byte("\r\n"))
			return part, true
		}
	}
	limit := min(len(data), 8192)
	if i := bytes.Index(data[2:limit], []byte("\r\n\r\n")); i >= 0 {
		header := data[2 : 2+i]
		if bytes.Contains(header, []byte("Path:audio")) {
			return data[2+i+4:], true
		}
	}
	return nil, false
}

func randomID() (string, error) { return randomHex(16, false) }

func randomMUID() (string, error) { return randomHex(16, true) }

func randomHex(n int, upper bool) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	s := hex.EncodeToString(b)
	if upper {
		s = strings.ToUpper(s)
	}
	return s, nil
}

// secMSGEC mirrors edge-tts's Windows-file-time token. It is versioned with
// the Edge client; a future protocol change should update these constants
// instead of making app startup depend on a remote service.
func secMSGEC(now time.Time) string {
	const winEpoch = int64(11644473600)
	const fiveMinutes = int64(300)
	ticks := now.Unix() + winEpoch
	ticks -= ticks % fiveMinutes
	ticks *= 10_000_000
	raw := strconv.FormatInt(ticks, 10) + trustedClientToken
	digest := edgeDigest([]byte(raw))
	a, b := cs64([]byte(raw), digest[:])
	var packed [8]byte
	binary.LittleEndian.PutUint32(packed[:4], a)
	binary.LittleEndian.PutUint32(packed[4:], b)
	return strings.ToUpper(hex.EncodeToString(packed[:])) + "-" +
		strings.ToUpper(hex.EncodeToString(digest[:]))
}

// The tables and hash functions below are a direct port of edge-tts's DRM v2
// token implementation (src/edge_tts/drm.py). They are intentionally local:
// the token must be computed without spawning Python or another runtime, and
// a service change should fail at synthesis time rather than app startup.
var (
	edgeInitial = [8]uint32{
		0x6A09E667, 0xBB67AE85, 0x3C6EF372, 0xA54FF53A,
		0x510E527F, 0x9B05688C, 0x1F83D9AB, 0x5BE0CD19,
	}
	edgeState = [8]uint32{
		0xFD9FBEA2, 0x91243CE7, 0xBE499094, 0xCD2E1E0A,
		0x6C006F49, 0x04BD35AB, 0xFEB0A7E4, 0x03EFFBD2,
	}
	edgeSchedule = [14]uint32{
		0xEB24BF9E, 0x1558691F, 0xA0C09EE2, 0x0CFA32BA,
		0xA622EE8C, 0xD1DD9491, 0xC0DD25A0, 0xF9E70AB6,
		0xF0C31573, 0x7058CE4E, 0x7188E606, 0x00E5AB33,
		0xD258B060, 0x72766564,
	}
	edgeRoundConstants = [64]uint32{
		0x428A2F98, 0x71374491, 0xB5C0FBCF, 0xE9B5DBA5,
		0x3956C25B, 0x59F111F1, 0x923F82A4, 0xAB1C5ED5,
		0xD807AA98, 0x12835B01, 0x243185BE, 0x550C7DC3,
		0x72BE5D74, 0x80DEB1FE, 0x9BDC06A7, 0xC19BF174,
		0xE49B69C1, 0xEFBE4786, 0x0FC19DC6, 0x240CA1CC,
		0x2DE92C6F, 0x4A7484AA, 0x5CB0A9DC, 0x76F988DA,
		0x983E5152, 0xA831C66D, 0xB00327C8, 0xBF597FC7,
		0xC6E00BF3, 0xD5A79147, 0x06CA6351, 0x14292967,
		0x27B70A85, 0x2E1B2138, 0x4D2C6DFC, 0x53380D13,
		0x650A7354, 0x766A0ABB, 0x81C2C92E, 0x92722C85,
		0xA2BFE8A1, 0xA81A664B, 0xC24B8B70, 0xC76C51A3,
		0xD192E819, 0xD6990624, 0xF40E3585, 0x106AA070,
		0x19A4C116, 0x1E376C08, 0x2748774C, 0x34B0BCB5,
		0x391C0CB3, 0x4ED8AA4A, 0x5B9CCA4F, 0x682E6FF3,
		0x748F82EE, 0x78A5636F, 0x84C87814, 0x8CC70208,
		0x90BEFFFA, 0xA4506CEB, 0xBEF9A3F7, 0xC67178F2,
	}
)

const (
	edgeAdjustment    = 0xC9DC06A7
	edgeSigma0Adjust  = 0x059C0B80
	edgeSigma1Adjust  = 0x000B92C0
	edgeRoundMask     = 0xFFFFFFFF
	edgeBlockConstant = 14
)

func edgeDigest(data []byte) [32]byte {
	var out [32]byte
	if len(data) < 7 {
		return out
	}
	length := 57 + len(data)
	padLen := (55 - length) % 64
	if padLen < 0 {
		padLen += 64
	}
	padded := make([]byte, 0, len(data)-7+1+padLen+8)
	padded = append(padded, data[7:]...)
	padded = append(padded, 0x80)
	padded = append(padded, make([]byte, padLen)...)
	var tail [8]byte
	binary.BigEndian.PutUint64(tail[:], uint64(length)*8)
	padded = append(padded, tail[:]...)

	state := edgeInit(data[:7])
	words := make([]uint32, 64)
	for off := 0; off < len(padded); off += 64 {
		for i := 0; i < 16; i++ {
			words[i] = binary.BigEndian.Uint32(padded[off+i*4 : off+i*4+4])
		}
		edgeExpand(words, 16)
		working := edgeRounds(state, words, 0)
		for i := range state {
			state[i] += working[i]
		}
	}
	for i, v := range state {
		binary.BigEndian.PutUint32(out[i*4:i*4+4], v)
	}
	return out
}

func edgeInit(first []byte) [8]uint32 {
	words := make([]uint32, 64)
	words[14] = uint32(first[0])<<16 | uint32(first[1])<<8 | uint32(first[2])
	words[15] = binary.BigEndian.Uint32(first[3:7])
	for i := 16; i < 30; i++ {
		value := edgeSchedule[i-16]
		if i-2 >= edgeBlockConstant {
			if i == 16 {
				value += edgeSigma1(words[i-2]) ^ edgeSigma1Adjust
			} else {
				value += edgeSigma1(words[i-2])
			}
		}
		if i-7 >= edgeBlockConstant {
			value += words[i-7]
		}
		if i-15 >= edgeBlockConstant {
			if i == 29 {
				value += edgeSigma0(words[i-15]) ^ edgeSigma0Adjust
			} else {
				value += edgeSigma0(words[i-15])
			}
		}
		words[i] = value
	}
	words[30] = edgeSigma1(words[28]) + words[23] + edgeSigma0(words[15]) +
		words[14] + edgeAdjustment - edgeRoundConstants[edgeBlockConstant]
	edgeExpand(words, 31)
	working := edgeRounds(edgeState, words, edgeBlockConstant)
	var out [8]uint32
	for i := range out {
		out[i] = edgeInitial[i] + working[i]
	}
	return out
}

func edgeExpand(words []uint32, first int) {
	for i := first; i < 64; i++ {
		x, y := words[i-2], words[i-15]
		words[i] = edgeSigma1(x) + words[i-7] + edgeSigma0(y) + words[i-16]
	}
}

func edgeSigma0(v uint32) uint32 {
	return (v >> 7) ^ (v << 25) ^ (v >> 18) ^ (v << 14) ^ (v >> 3)
}

func edgeSigma1(v uint32) uint32 {
	return (v >> 17) ^ (v << 15) ^ (v >> 19) ^ (v << 13) ^ (v >> 10)
}

func edgeRounds(state [8]uint32, words []uint32, first int) [8]uint32 {
	a, b, c, d, e, f, g, h := state[0], state[1], state[2], state[3], state[4], state[5], state[6], state[7]
	constants := edgeRoundConstants[:]
	if first == edgeBlockConstant {
		constants = append([]uint32(nil), edgeRoundConstants[:]...)
		constants[edgeBlockConstant] = edgeAdjustment
	}
	aligned := ((first + 7) / 8) * 8
	if aligned > 64 {
		aligned = 64
	}
	for i := first; i < aligned; i++ {
		rotE := uint64(e) * 0x100000001
		rotA := uint64(a) * 0x100000001
		t1 := uint64(h) + ((rotE >> 6) ^ (rotE >> 11) ^ (rotE >> 25)) +
			uint64(g^(e&(f^g))) + uint64(constants[i]) + uint64(words[i])
		t2 := ((rotA >> 2) ^ (rotA >> 13) ^ (rotA >> 22)) +
			uint64((a&b)|(c&(a|b)))
		a, b, c, d, e, f, g, h = uint32((t1+t2)&edgeRoundMask), a, b, c,
			uint32((uint64(d)+t1)&edgeRoundMask), e, f, g
	}
	// Eight rounds share one pass. Seven explicit i++ steps below and the
	// loop's own increment advance to the next group of eight.
	for i := aligned; i < 64; i++ {
		// The official token implementation unrolls eight rounds at a time.
		// Keeping the same register rotation is important: this is not a
		// generic SHA-256 call, despite the familiar round constants.
		re := uint64(e) * 0x100000001
		ra := uint64(a) * 0x100000001
		t1 := uint64(h) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(g^(e&(f^g))) + uint64(constants[i]) + uint64(words[i])
		t2 := ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) +
			uint64((a&b)|(c&(a|b)))
		d = uint32(uint64(d) + t1)
		h = uint32(t1 + t2)

		i++
		re = uint64(d) * 0x100000001
		ra = uint64(h) * 0x100000001
		t1 = uint64(g) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(f^(d&(e^f))) + uint64(constants[i]) + uint64(words[i])
		c = uint32(uint64(c) + t1)
		g = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((h&a)|(b&(h|a))))

		i++
		re = uint64(c) * 0x100000001
		ra = uint64(g) * 0x100000001
		t1 = uint64(f) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(e^(c&(d^e))) + uint64(constants[i]) + uint64(words[i])
		b = uint32(uint64(b) + t1)
		f = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((g&h)|(a&(g|h))))

		i++
		re = uint64(b) * 0x100000001
		ra = uint64(f) * 0x100000001
		t1 = uint64(e) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(d^(b&(c^d))) + uint64(constants[i]) + uint64(words[i])
		a = uint32(uint64(a) + t1)
		e = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((f&g)|(h&(f|g))))

		i++
		re = uint64(a) * 0x100000001
		ra = uint64(e) * 0x100000001
		t1 = uint64(d) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(c^(a&(b^c))) + uint64(constants[i]) + uint64(words[i])
		h = uint32(uint64(h) + t1)
		d = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((e&f)|(g&(e|f))))

		i++
		re = uint64(h) * 0x100000001
		ra = uint64(d) * 0x100000001
		t1 = uint64(c) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(b^(h&(a^b))) + uint64(constants[i]) + uint64(words[i])
		g = uint32(uint64(g) + t1)
		c = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((d&e)|(f&(d|e))))

		i++
		re = uint64(g) * 0x100000001
		ra = uint64(c) * 0x100000001
		t1 = uint64(b) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(a^(g&(h^a))) + uint64(constants[i]) + uint64(words[i])
		f = uint32(uint64(f) + t1)
		b = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((c&d)|(e&(c|d))))

		i++
		re = uint64(f) * 0x100000001
		ra = uint64(b) * 0x100000001
		t1 = uint64(a) + ((re >> 6) ^ (re >> 11) ^ (re >> 25)) +
			uint64(h^(f&(g^h))) + uint64(constants[i]) + uint64(words[i])
		e = uint32(uint64(e) + t1)
		a = uint32(t1 + ((ra >> 2) ^ (ra >> 13) ^ (ra >> 22)) + uint64((b&c)|(d&(b|c))))
	}
	return [8]uint32{a, b, c, d, e, f, g, h}
}

var cs64Coefficients = [...][2]uint32{
	{0xE82E91B1, 0xB32700D0},
	{0x44DE24C6, 0x88DFF51D},
	{0x3BEB65BC, 0x29514038},
	{0xC89C5933, 0xB328CBDF},
	{0x8D1EC211, 0xD405B4D5},
	{0x314EF5D5, 0x26E55F3C},
	{0xE92491B1, 0x607801C6},
	{0xF0A5B9D5, 0x82B2C1FB},
	{0x06064CF3, 0xFA51A3DA},
	{0xDA79FA60, 0x207CC464},
	{0xBED20560, 0x3C3C74F3},
	{0x89F9C9F8, 0xD2D14B61},
	{0x35FA38C6, 0xBB04A2C1},
	{0xCB49E3C6, 0xC5626167},
}

func cs64(data, digest []byte) (uint32, uint32) {
	keyA := binary.LittleEndian.Uint32(digest[0:4]) | 1
	keyB := binary.LittleEndian.Uint32(digest[4:8]) | 1
	factors := [2]uint32{
		keyA * 0x82893933,
		keyB * 0x82893933,
	}
	terms := make([]uint32, 0, len(cs64Coefficients)+len(data)+1)
	offsets := make([]uint32, 0, cap(terms))
	for i, c := range cs64Coefficients {
		terms = append(terms, c[0]*factors[i%2])
		offsets = append(offsets, c[1])
	}
	for i, word := range wordsLE4Even(append([]byte{0}, data...)) {
		term := word * keyA
		offset := rol16(word) * 0xEF0569FB
		if i%2 == 1 {
			term = word * keyB
			offset = rol16(word) * 0xC31713DB
		}
		if i == 0 {
			term += 0xF2F90B1A * factors[0]
			offset += 0x0B1A0000
		}
		terms = append(terms, term)
		offsets = append(offsets, offset)
	}

	var swapAcc, swapLast, state, acc uint32
	for i := 0; i < len(terms); i += 2 {
		x, y := terms[i], terms[i+1]
		t := rol16(offsets[i] + x)
		q := t * 0x76F50F34
		swapAcc += rol16(q)*0xC3EFEA97 + q
		t = rol16(offsets[i+1] + y)
		q = t * 0x1881CE3C
		swapLast = rol16(q)*0x35BD1EC9 + q
		swapAcc += swapLast

		state = state*keyA + x
		state = rol16(state) * 0xCF98B111
		state = rol16(state) * 0x87085B9F
		state = rol16(state) * 0x12CEB96D
		state = rol16(state) * 0x257E1D83
		acc += state
		t = state*keyB + y
		t = rol16(t) * 0xA27416F5
		t = rol16(t) * 0xD38396FF
		state = rol16(rol16(t)*0x7C932B89) * 0xBFA49F69
		acc += state
	}
	return swapLast ^ state, swapAcc ^ acc
}

func wordsLE4Even(data []byte) []uint32 {
	padded := make([]byte, (len(data)+3)/4*4)
	copy(padded, data)
	words := make([]uint32, 0, len(padded)/4+1)
	for i := 0; i < len(padded); i += 4 {
		words = append(words, binary.LittleEndian.Uint32(padded[i:i+4]))
	}
	if len(words)%2 != 0 {
		words = append(words, 0)
	}
	return words
}

func rol16(v uint32) uint32 { return v<<16 | v>>16 }
