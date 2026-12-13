package blockchain

import (
	"sort"
	"sync"
	"time"
)

// Chain adalah rantai blok yang aman dipakai dari banyak request sekaligus.
type Chain struct {
	mu     sync.RWMutex
	blocks []Block
}

// NewChain membuat rantai baru berisi blok genesis saja.
// Blok berikutnya semua catatan asli dari permainan.
func NewChain() *Chain {
	c := &Chain{}
	genesis := Block{
		Index:     0,
		Timestamp: time.Now(),
		Event:     Event{Type: EventGenesis, Detail: "Blok Genesis Baja-X"},
		PrevHash:  "0",
	}
	genesis.mine()
	c.blocks = append(c.blocks, genesis)
	return c
}

// FromBlocks memulihkan rantai dari data yang tersimpan.
func FromBlocks(blocks []Block) *Chain {
	return &Chain{blocks: blocks}
}

// AddEvent menambang blok baru dari satu kejadian game lalu menambahkannya.
func (c *Chain) AddEvent(e Event) Block {
	c.mu.Lock()
	defer c.mu.Unlock()
	sebelum := c.blocks[len(c.blocks)-1]
	b := Block{
		Index:     sebelum.Index + 1,
		Timestamp: time.Now(),
		Event:     e,
		PrevHash:  sebelum.Hash,
	}
	b.mine()
	c.blocks = append(c.blocks, b)
	return b
}

// Blocks mengembalikan salinan semua blok.
func (c *Chain) Blocks() []Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	salinan := make([]Block, len(c.blocks))
	copy(salinan, c.blocks)
	return salinan
}

// Valid memeriksa sambungan hash dan isi tiap blok.
func (c *Chain) Valid() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for i := 1; i < len(c.blocks); i++ {
		if c.blocks[i].PrevHash != c.blocks[i-1].Hash {
			return false
		}
		if c.blocks[i].calculateHash() != c.blocks[i].Hash {
			return false
		}
	}
	return true
}

// LeaderboardEntry adalah satu baris papan peringkat speedrun.
type LeaderboardEntry struct {
	Rank            int       `json:"rank"`
	Player          string    `json:"player"`
	DurationSeconds float64   `json:"duration_seconds"`
	BlockIndex      int       `json:"block_index"`
	RecordedAt      time.Time `json:"recorded_at"`
}

// Leaderboard mengambil semua catatan speedrun, tercepat paling atas.
func (c *Chain) Leaderboard() []LeaderboardEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var hasil []LeaderboardEntry
	for _, b := range c.blocks {
		if b.Event.Type == EventSpeedrun {
			hasil = append(hasil, LeaderboardEntry{
				Player:          b.Event.Player,
				DurationSeconds: b.Event.DurationSeconds,
				BlockIndex:      b.Index,
				RecordedAt:      b.Timestamp,
			})
		}
	}
	sort.Slice(hasil, func(i, j int) bool {
		return hasil[i].DurationSeconds < hasil[j].DurationSeconds
	})
	for i := range hasil {
		hasil[i].Rank = i + 1
	}
	if hasil == nil {
		hasil = []LeaderboardEntry{}
	}
	return hasil
}

// TamperDemo mengubah data blok lama tanpa menghitung ulang hash,
// untuk menunjukkan validasi akan mendeteksi perubahan itu.
// Catatan: simulasi ini mengubah data di server yang sama, bukan serangan
// dari luar. Ini hanya peragaan cara deteksinya bekerja.
func (c *Chain) TamperDemo() {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Utamakan blok speedrun, seolah rekor lama diubah jadi lebih cepat.
	for i := range c.blocks {
		if c.blocks[i].Event.Type == EventSpeedrun {
			c.blocks[i].Event.DurationSeconds = 1
			c.blocks[i].Event.Detail = c.blocks[i].Event.Player + " selesai dalam 1 detik (diubah diam-diam)"
			return
		}
	}
	if len(c.blocks) > 1 {
		c.blocks[1].Event.Detail = c.blocks[1].Event.Detail + " dan 999999 koin (diubah diam-diam)"
	}
}

// Reset mengembalikan rantai ke keadaan awal.
func (c *Chain) Reset() {
	baru := NewChain()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blocks = baru.blocks
}