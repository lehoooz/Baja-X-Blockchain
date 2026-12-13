package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Jenis kejadian yang boleh dicatat dari game Baja-X.
const (
	EventGenesis      = "genesis"
	EventLevelEnter   = "level_enter"
	EventSkin         = "skin"
	EventBossDefeated = "boss_defeated"
	EventSpeedrun     = "speedrun"
	EventManual       = "manual"
)

// Event adalah isi satu catatan dari game.
type Event struct {
	Type            string  `json:"type"`
	Player          string  `json:"player,omitempty"`
	Detail          string  `json:"detail"`
	DurationSeconds float64 `json:"duration_seconds,omitempty"`
}

// Block adalah satu blok dalam rantai.
type Block struct {
	Index     int       `json:"index"`
	Timestamp time.Time `json:"timestamp"`
	Event     Event     `json:"event"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
	Nonce     int       `json:"nonce"`
}

// difficulty adalah jumlah angka nol di awal hash yang dicari saat mining.
const difficulty = "000"

func (b Block) calculateHash() string {
	isi := fmt.Sprintf("%d|%s|%s|%s|%s|%f|%s|%d",
		b.Index,
		b.Timestamp.Format(time.RFC3339Nano),
		b.Event.Type,
		b.Event.Player,
		b.Event.Detail,
		b.Event.DurationSeconds,
		b.PrevHash,
		b.Nonce,
	)
	jumlah := sha256.Sum256([]byte(isi))
	return hex.EncodeToString(jumlah[:])
}

// mine mencari nonce sampai hash diawali difficulty (proof of work sederhana).
func (b *Block) mine() {
	for {
		b.Hash = b.calculateHash()
		if strings.HasPrefix(b.Hash, difficulty) {
			return
		}
		b.Nonce++
	}
}
