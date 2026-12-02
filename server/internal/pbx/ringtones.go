package pbx

import (
	"context"
	"database/sql"
	"maps"
	"slices"
	"strconv"

	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// RingtonesKey is the settings row with RingtoneSettings as JSON.
const RingtonesKey = "ringtones"

// MaxRingtone is the highest ringtone number. Phones map the tones 1 to MaxRingtone to their own
// sounds (Yealink: Ring1.wav to Ring8.wav).
const MaxRingtone = 8

// RingtoneSettings pick the ringtone desk phones play for a call. A tone is 0 (the phone's own
// ringtone) or 1 to MaxRingtone. Kiestoon tags each call with an Alert-Info header (info=kt-ring<n>)
// and provisioning tells the phones which sound belongs to each tag.
type RingtoneSettings struct {
	// Internal is the tone for calls from colleagues (extension to extension, also through a ring
	// group or queue).
	Internal int `json:"internal"`
	// External is the tone for calls from trunks whose number has no tone of its own.
	External int `json:"external"`
	// Numbers are the tones of trunk numbers (as stored in trunk_numbers). A number that is not
	// listed follows External; 0 is the phone's own ringtone.
	Numbers map[string]int `json:"numbers"`
	// Custom are uploaded ringtones. Their numbers start at FirstCustomRingtone.
	Custom []CustomRingtone `json:"custom"`
}

// CustomRingtone is an uploaded ringtone: an 8 kHz, 16-bit mono WAV file the phones download.
type CustomRingtone struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// File is the file name in the ringtones directory and on the phone (kt<id>-<name>.wav).
	File string `json:"file"`
	// Token is the random directory the phones download the file from.
	Token      string `json:"token"`
	DurationMS int64  `json:"durationMs"`
}

// FirstCustomRingtone is the number of the first uploaded ringtone.
const FirstCustomRingtone = 101

// MaxCustomRingtones caps the uploads.
const MaxCustomRingtones = 10

// MaxRingtonesInUse is how many different tones may be in use at once: Yealink phones hold 10
// Alert-Info rules.
const MaxRingtonesInUse = 10

// RingtoneTag is the Alert-Info info value of ringtone n, which the phones match.
func RingtoneTag(n int) string { return "kt-ring" + strconv.Itoa(n) }

// LoadRingtones reads the ringtone settings.
func LoadRingtones(ctx context.Context, db *sql.DB) (RingtoneSettings, error) {
	s := RingtoneSettings{}
	err := store.GetJSON(ctx, db, RingtonesKey, &s)
	if s.Numbers == nil {
		s.Numbers = map[string]int{}
	}
	return s, err
}

func (s RingtoneSettings) validTone(t int) bool {
	if t >= 0 && t <= MaxRingtone {
		return true
	}
	return s.CustomByID(t) != nil
}

// CustomByID returns the uploaded ringtone with that number, or nil.
func (s RingtoneSettings) CustomByID(id int) *CustomRingtone {
	for i := range s.Custom {
		if s.Custom[i].ID == id {
			return &s.Custom[i]
		}
	}
	return nil
}

// InUse are the tones (not 0) that calls can carry, sorted.
func (s RingtoneSettings) InUse() []int {
	seen := map[int]bool{}
	for _, t := range append([]int{s.Internal, s.External}, slices.Collect(maps.Values(s.Numbers))...) {
		if t > 0 {
			seen[t] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// Forget removes every use of tone t (an uploaded ringtone that was deleted): internal and external
// go back to the phone's own ringtone, numbers follow external again.
func (s *RingtoneSettings) Forget(t int) {
	if s.Internal == t {
		s.Internal = 0
	}
	if s.External == t {
		s.External = 0
	}
	for n, v := range s.Numbers {
		if v == t {
			delete(s.Numbers, n)
		}
	}
}

// Validate checks the settings and normalizes the numbers.
func (s *RingtoneSettings) Validate() error {
	if !s.validTone(s.Internal) {
		return invalid("invalid", "internal")
	}
	if !s.validTone(s.External) {
		return invalid("invalid", "external")
	}
	if len(s.Numbers) > MaxTrunkNumbers*4 {
		return invalid("too_large", "numbers")
	}
	clean := make(map[string]int, len(s.Numbers))
	for n, t := range s.Numbers {
		d := NormalizeDID(n)
		if !numberRe.MatchString(d) {
			return invalid("invalid", "numbers")
		}
		if !s.validTone(t) {
			return invalid("invalid", "numbers")
		}
		clean[d] = t
	}
	s.Numbers = clean
	if len(s.InUse()) > MaxRingtonesInUse {
		return invalid("too_many", "numbers")
	}
	return nil
}

// Enabled reports whether any call gets a ringtone tag.
func (s RingtoneSettings) Enabled() bool {
	if s.Internal > 0 || s.External > 0 {
		return true
	}
	for _, t := range s.Numbers {
		if t > 0 {
			return true
		}
	}
	return false
}
