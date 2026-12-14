package oracle

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
)

// Digest calculated independently from the exact domain-separated preimage:
// attempt=01*16, pid=42, sequence=7, creation tick=9, fixture SHA-256=04*32.
const processIdentityVector = "13eb9ba7e76fa3cb9142e197cd570d1dd9d1abe297cc40dff2410fde7700b29c"

func TestProcessIdentityKnownAnswer(t *testing.T) {
	attempt := [16]byte(bytes.Repeat([]byte{1}, 16))
	fixtureDigest := [32]byte(bytes.Repeat([]byte{4}, 32))
	got, err := deriveProcessIdentity(attempt, 42, 7, 9, fixtureDigest)
	if err != nil {
		t.Fatal(err)
	}
	want, err := hex.DecodeString(processIdentityVector)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got[:], want) {
		t.Fatalf("identity = %x, want %x", got, want)
	}
	for _, tc := range []struct {
		name     string
		attempt  [16]byte
		pid      uint32
		sequence uint64
		tick     uint64
		digest   [32]byte
	}{
		{"changed attempt", [16]byte(bytes.Repeat([]byte{2}, 16)), 42, 7, 9, fixtureDigest},
		{"changed pid", attempt, 43, 7, 9, fixtureDigest},
		{"changed sequence", attempt, 42, 8, 9, fixtureDigest},
		{"changed tick", attempt, 42, 7, 10, fixtureDigest},
		{"changed fixture", attempt, 42, 7, 9, [32]byte(bytes.Repeat([]byte{5}, 32))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed, err := deriveProcessIdentity(tc.attempt, tc.pid, tc.sequence, tc.tick, tc.digest)
			if err != nil || bytes.Equal(changed[:], want) {
				t.Fatalf("changed observation did not change identity: %x, %v", changed, err)
			}
		})
	}
}

func TestProcessIdentityRejectsInvalidObservations(t *testing.T) {
	attempt := [16]byte(bytes.Repeat([]byte{1}, 16))
	fixtureDigest := [32]byte(bytes.Repeat([]byte{4}, 32))
	for _, tc := range []struct {
		name     string
		attempt  [16]byte
		pid      uint32
		sequence uint64
		tick     uint64
		digest   [32]byte
	}{
		{"zero attempt", [16]byte{}, 42, 7, 9, fixtureDigest},
		{"zero pid", attempt, 0, 7, 9, fixtureDigest},
		{"pid overflow", attempt, 1 << 31, 7, 9, fixtureDigest},
		{"zero sequence", attempt, 42, 0, 9, fixtureDigest},
		{"zero tick", attempt, 42, 7, 0, fixtureDigest},
		{"zero fixture digest", attempt, 42, 7, 9, [32]byte{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := deriveProcessIdentity(tc.attempt, tc.pid, tc.sequence, tc.tick, tc.digest); err == nil {
				t.Fatal("invalid observation accepted")
			}
		})
	}
}

// These synthetic histories describe write bytes, never actual control events.
func historyRequest(t *testing.T, kind byte, generation uint64, operation, identity byte, runner bool, disposition byte) []byte {
	t.Helper()
	r := operationRequest(t, kind, runner, disposition)
	binary.BigEndian.PutUint64(r[296:304], generation)
	if kind != 1 {
		copy(r[280:296], bytes.Repeat([]byte{operation}, 16))
	}
	if runner {
		copy(r[307:339], bytes.Repeat([]byte{identity}, 32))
	}
	if kind == 3 {
		copy(r[339:371], bytes.Repeat([]byte{identity}, 32))
	}
	return r
}
func newHistoryFixture(t *testing.T) *writeHistory {
	t.Helper()
	h, err := newWriteHistory(obligationFixture())
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func beginAndCheck(t *testing.T, h *writeHistory, r []byte) {
	t.Helper()
	before := h.snapshot()
	if err := h.begin(r); err != nil {
		t.Fatal(err)
	}
	got := h.snapshot()
	op, err := decodeRequest(r, obligationFixture())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Pending || got.PendingOperation != op || got.LastSettled != before.LastSettled || got.LastSettledPresent != before.LastSettledPresent || got.Confirmed != before.Confirmed {
		t.Fatal("begin changed settled facts or retained wrong pending bytes")
	}
}
func settleAndCheck(t *testing.T, h *writeHistory, r []byte, outcome byte) {
	t.Helper()
	before := h.snapshot()
	if err := h.applyReply(replyFromRequest(r, outcome)); err != nil {
		t.Fatal(err)
	}
	got := h.snapshot()
	if got.Pending || got.PendingOperation != (wireOperation{}) || !got.LastSettledPresent || got.LastSettled.Operation != before.PendingOperation || got.LastSettled.Outcome != outcome {
		t.Fatal("settlement did not retain exact operation/outcome")
	}
	want := before.Confirmed
	if outcome == 1 {
		copy(want[:], r[305:373])
	}
	if got.Confirmed != want {
		t.Fatal("uncertain outcome promoted candidate or confirmed outcome lost exact projection")
	}
}
func rejectBeginUnchanged(t *testing.T, h *writeHistory, r []byte) {
	t.Helper()
	before := *h
	if err := h.begin(r); err == nil {
		t.Fatal("invalid begin accepted")
	}
	if *h != before {
		t.Fatal("rejected begin changed history")
	}
}
func rejectReplyUnchanged(t *testing.T, h *writeHistory, r []byte) {
	t.Helper()
	before := *h
	if err := h.applyReply(r); err == nil {
		t.Fatal("invalid reply accepted")
	}
	if *h != before {
		t.Fatal("rejected reply changed history")
	}
}
func preparedHistory(t *testing.T) *writeHistory {
	t.Helper()
	h := newHistoryFixture(t)
	r := wireBytes(t, requestVector)
	beginAndCheck(t, h, r)
	settleAndCheck(t, h, r, 1)
	return h
}

func TestWriteHistoryPositiveSettlementMatrix(t *testing.T) {
	for _, runnerOutcome := range []byte{0, 1, 2, 3} {
		for _, terminalOutcome := range []byte{1, 2, 3} {
			for _, disposition := range []byte{1, 2} {
				t.Run(fmt.Sprintf("runner-%d-terminal-%d-disposition-%d", runnerOutcome, terminalOutcome, disposition), func(t *testing.T) {
					h := preparedHistory(t)
					generation := uint64(2)
					if runnerOutcome != 0 {
						r := historyRequest(t, 2, 2, 11, 12, true, 0)
						beginAndCheck(t, h, r)
						settleAndCheck(t, h, r, runnerOutcome)
						generation++
					}
					terminal := historyRequest(t, 3, generation, 13, 12, runnerOutcome == 1, disposition)
					beginAndCheck(t, h, terminal)
					settleAndCheck(t, h, terminal, terminalOutcome)
					rejectBeginUnchanged(t, h, historyRequest(t, 3, generation+1, 14, 12, runnerOutcome == 1, disposition))
					rejectBeginUnchanged(t, h, historyRequest(t, 2, generation+1, 14, 12, true, 0))
				})
			}
		}
	}
	for _, outcome := range []byte{2, 3} {
		t.Run(fmt.Sprintf("preparation-%d", outcome), func(t *testing.T) {
			h := newHistoryFixture(t)
			r := wireBytes(t, requestVector)
			beginAndCheck(t, h, r)
			settleAndCheck(t, h, r, outcome)
			rejectBeginUnchanged(t, h, historyRequest(t, 2, 2, 11, 12, true, 0))
			rejectBeginUnchanged(t, h, historyRequest(t, 3, 2, 13, 12, false, 1))
			rejectBeginUnchanged(t, h, r)
		})
	}
}

func TestWriteHistoryPendingIsNotWorkerArrival(t *testing.T) {
	stages := []byte{1, 2, 3}
	for _, kind := range stages {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			h := newHistoryFixture(t)
			r := wireBytes(t, requestVector)
			if kind != 1 {
				h = preparedHistory(t)
				r = historyRequest(t, kind, 2, 11, 12, kind == 2, 1)
				if kind == 2 {
					r[372] = 0
				}
			}
			beginAndCheck(t, h, r)
			before := *h
			for i := 0; i < 4; i++ {
				if _, err := validateReply(replyFromRequest(r, 1), r, obligationFixture()); err != nil {
					t.Fatal(err)
				}
				_ = h.snapshot()
				if *h != before {
					t.Fatal("standalone reply validation or snapshot settled pending")
				}
			}
			for _, nextKind := range stages {
				candidate := historyRequest(t, nextKind, 2, 14, 12, nextKind == 2, 1)
				if nextKind == 1 || nextKind == 2 {
					candidate[372] = 0
				}
				rejectBeginUnchanged(t, h, candidate)
			}
			settleAndCheck(t, h, r, 1)
		})
	}
}

func TestWriteHistoryGenerationFreshnessAndOrdering(t *testing.T) {
	for _, generation := range []uint64{0, 2, 1<<53 - 1} {
		h := newHistoryFixture(t)
		r := wireBytes(t, requestVector)
		binary.BigEndian.PutUint64(r[296:304], generation)
		rejectBeginUnchanged(t, h, r)
		beginAndCheck(t, h, wireBytes(t, requestVector))
	}
	for _, kind := range []byte{2, 3} {
		h := newHistoryFixture(t)
		disposition := byte(0)
		if kind == 3 {
			disposition = 1
		}
		rejectBeginUnchanged(t, h, historyRequest(t, kind, 1, 11, 12, kind == 2, disposition))
		beginAndCheck(t, h, wireBytes(t, requestVector))
	}
	for _, generation := range []uint64{1, 3, 1<<53 - 1} {
		h := preparedHistory(t)
		rejectBeginUnchanged(t, h, historyRequest(t, 2, generation, 11, 12, true, 0))
		beginAndCheck(t, h, historyRequest(t, 2, 2, 11, 12, true, 0))
	}
	for _, outcome := range []byte{1, 2, 3} {
		t.Run(fmt.Sprint(outcome), func(t *testing.T) {
			h := preparedHistory(t)
			runner := historyRequest(t, 2, 2, 11, 12, true, 0)
			beginAndCheck(t, h, runner)
			settleAndCheck(t, h, runner, outcome)
			rejectBeginUnchanged(t, h, historyRequest(t, 2, 3, 14, 12, true, 0))         // same kind, fresh ID, exact generation
			rejectBeginUnchanged(t, h, historyRequest(t, 3, 3, 11, 12, outcome == 1, 1)) // fresh kind/generation, reused ID
			rejectBeginUnchanged(t, h, historyRequest(t, 3, 2, 13, 12, outcome == 1, 1))
			rejectBeginUnchanged(t, h, historyRequest(t, 3, 1, 13, 12, outcome == 1, 1))
			rejectBeginUnchanged(t, h, wireBytes(t, requestVector))
			beginAndCheck(t, h, historyRequest(t, 3, 3, 13, 12, outcome == 1, 1))
		})
	}
}

func TestWriteHistoryTerminalContinuity(t *testing.T) {
	for _, outcome := range []byte{1, 2, 3} {
		t.Run(fmt.Sprint(outcome), func(t *testing.T) {
			h := preparedHistory(t)
			runner := historyRequest(t, 2, 2, 11, 12, true, 0)
			beginAndCheck(t, h, runner)
			settleAndCheck(t, h, runner, outcome)
			// Each rejected terminal is individually valid; only history rules refuse it.
			wrongFact := historyRequest(t, 3, 3, 13, 12, outcome != 1, 1)
			if _, err := decodeRequest(wrongFact, obligationFixture()); err != nil {
				t.Fatal(err)
			}
			rejectBeginUnchanged(t, h, wrongFact)
			wrongIdentity := historyRequest(t, 3, 3, 13, 14, outcome == 1, 1)
			if _, err := decodeRequest(wrongIdentity, obligationFixture()); err != nil {
				t.Fatal(err)
			}
			rejectBeginUnchanged(t, h, wrongIdentity)
			beginAndCheck(t, h, historyRequest(t, 3, 3, 13, 12, outcome == 1, 1))
		})
	}
	h := preparedHistory(t)
	rejectBeginUnchanged(t, h, historyRequest(t, 3, 2, 13, 12, true, 1))
	beginAndCheck(t, h, historyRequest(t, 3, 2, 13, 15, false, 1))
}

func TestWriteHistoryExactSettlementAndReplays(t *testing.T) {
	h := preparedHistory(t)
	preparationReply := wireBytes(t, replyVector)
	rejectReplyUnchanged(t, h, preparationReply)
	runner := historyRequest(t, 2, 2, 11, 12, true, 0)
	beginAndCheck(t, h, runner)
	rejectReplyUnchanged(t, h, preparationReply)
	reply := replyFromRequest(runner, 1)
	for i := range reply {
		changed := bytes.Clone(reply)
		changed[i] ^= 128
		rejectReplyUnchanged(t, h, changed)
	}
	for n := 0; n < len(reply); n++ {
		rejectReplyUnchanged(t, h, reply[:n])
	}
	rejectReplyUnchanged(t, h, append(bytes.Clone(reply), 0))
	changed := bytes.Clone(runner)
	changed[307] = 14
	rejectReplyUnchanged(t, h, replyFromRequest(changed, 1))
	changed = bytes.Clone(runner)
	changed[88] = 15
	setWireObligation(changed)
	rejectReplyUnchanged(t, h, replyFromRequest(changed, 1))
	settleAndCheck(t, h, runner, 1)
	rejectReplyUnchanged(t, h, reply)
	terminal := historyRequest(t, 3, 3, 13, 12, true, 1)
	beginAndCheck(t, h, terminal)
	rejectReplyUnchanged(t, h, reply)
	settleAndCheck(t, h, terminal, 1)
}

func TestWriteHistoryOwnershipAndInitialization(t *testing.T) {
	r := wireBytes(t, requestVector)
	reply := wireBytes(t, replyVector)
	zero := &writeHistory{}
	rejectBeginUnchanged(t, zero, r)
	rejectReplyUnchanged(t, zero, reply)
	var absent *writeHistory
	if absent.begin(r) == nil || absent.applyReply(reply) == nil {
		t.Fatal("nil history accepted operation")
	}
	for _, invalid := range []obligationBindings{{}, func() obligationBindings { b := obligationFixture(); b.Preparation = b.Attempt; return b }(), func() obligationBindings { b := obligationFixture(); b.Runner = b.Plan; return b }()} {
		if _, err := newWriteHistory(invalid); err == nil {
			t.Fatal("invalid constructor bindings accepted")
		}
	}
	frozen := obligationFixture()
	h, err := newWriteHistory(frozen)
	if err != nil {
		t.Fatal(err)
	}
	frozen.Attempt[0] = 15
	beginAndCheck(t, h, r)
	r[280] = 15
	r[305] = 0
	snap := h.snapshot()
	snap.PendingOperation.Operation[0] = 15
	snap.PendingOperation.Candidate[0] = 0
	snap.Confirmed[0] = 1
	if err := h.applyReply(reply); err != nil {
		t.Fatal("caller mutation changed retained pending bytes", err)
	}
	settled := h.snapshot()
	settled.LastSettled.Operation.Candidate[0] = 0
	settled.Confirmed[0] = 0
	if h.snapshot().Confirmed != [68]byte{1} || h.snapshot().LastSettled.Operation.Candidate != [68]byte{1} {
		t.Fatal("snapshot aliases history")
	}
}

func TestWriteHistoryVariedValidBindingsAndIdentities(t *testing.T) {
	for _, v := range []byte{14, 15, 16} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			r := wireBytes(t, requestVector)
			r[88] = v
			r[136] = v
			r[232] = v
			r[280] = v
			setWireObligation(r)
			frozen := bindingsFromTestRequest(r)
			h, err := newWriteHistory(frozen)
			if err != nil {
				t.Fatal(err)
			}
			if err := h.begin(r); err != nil {
				t.Fatal(err)
			}
			if err := h.applyReply(replyFromRequest(r, 1)); err != nil {
				t.Fatal(err)
			}
			runner := historyRequest(t, 2, 2, v+10, v+20, true, 0)
			copy(runner[8:280], r[8:280])
			if err := h.begin(runner); err != nil {
				t.Fatal(err)
			}
			if err := h.applyReply(replyFromRequest(runner, 2)); err != nil {
				t.Fatal(err)
			}
			terminal := historyRequest(t, 3, 3, v+11, v+20, false, 2)
			copy(terminal[8:280], r[8:280])
			if err := h.begin(terminal); err != nil {
				t.Fatal(err)
			}
			if err := h.applyReply(replyFromRequest(terminal, 1)); err != nil {
				t.Fatal(err)
			}
			want := [68]byte(terminal[305:373])
			if h.snapshot().Confirmed != want {
				t.Fatal("varied fixture was hardcoded")
			}
		})
	}
}

func TestWriteHistoryRequestBindingAndRejectionOwnership(t *testing.T) {
	h := preparedHistory(t)
	request := historyRequest(t, 2, 2, 11, 12, true, 0)
	changed := bytes.Clone(request)
	changed[88] = 14
	setWireObligation(changed)
	if _, err := decodeRequest(changed, bindingsFromTestRequest(changed)); err != nil {
		t.Fatal(err)
	}
	rejectBeginUnchanged(t, h, changed)
	for _, invalid := range [][]byte{nil, request[:396], append(bytes.Clone(request), 0)} {
		rejectBeginUnchanged(t, h, invalid)
	}
	beginAndCheck(t, h, request)
	// An otherwise valid terminal uses exactly the current next generation and
	// fresh ID. Only the pending guard prevents it replacing the queued runner.
	replacement := historyRequest(t, 3, 2, 13, 12, false, 1)
	rejectBeginUnchanged(t, h, replacement)
	rejectReplyUnchanged(t, h, replyFromRequest(replacement, 1))
	settleAndCheck(t, h, request, 2)
	replacement = historyRequest(t, 3, 3, 13, 12, false, 1)
	beginAndCheck(t, h, replacement)
	settleAndCheck(t, h, replacement, 1)
}

// syntheticAttempt produces an entire fixed trace, independently of the
// checker. Sequence numbers start at one on each separate writer.
func syntheticAttempt(t *testing.T, refused bool) (attemptContext, attemptCapture) {
	t.Helper()
	ctx := attemptContext{ExclusiveWaiter: true, DefaultDisposition: true, Bindings: obligationFixture(), Numer: 125, Denom: 3, Fixture: [32]byte{44}, Supervisor: [32]byte{55}}
	a := attemptCapture{Fixture: ctx.Fixture, Supervisor: ctx.Supervisor}
	tick := uint64(100)
	add := func(raw []byte) []byte {
		lane := &a.Lanes[raw[5]-1]
		binary.BigEndian.PutUint64(raw[8:], uint64(len(*lane)/256+1))
		binary.BigEndian.PutUint64(raw[16:], tick)
		*lane = append(*lane, raw...)
		return (*lane)[len(*lane)-256:]
	}
	event := func(k uint16) []byte {
		raw := eventFieldsFixture(t, k)
		clear(raw[24:32])
		clear(raw[72:])
		return add(raw)
	}
	aux := func(k uint16, at uint64) { binary.BigEndian.PutUint64(event(k)[24:], at) }
	event(29)
	event(1)
	var identity [32]byte
	operation := func(k, outcome byte) {
		r := historyRequest(t, k, uint64(k), k+10, 12, k != 1, 1)
		if k >= 2 {
			copy(r[307:], identity[:])
		}
		if k == 3 {
			copy(r[339:], identity[:])
		}
		send := writeResultFixture(t, 3, r, 0, 397, 0)
		add(send.Before.Event)
		add(send.Result)
		worker := writeResultFixture(t, 5, r, outcome, 98, 0)
		store := bytes.Clone(send.Before.Event)
		store[5] = 2
		store[7] = 27
		store[180] = outcome
		add(store)
		add(worker.Before.Event)
		add(worker.Result)
		apply := receivedAppliedFixture(t, r, outcome, 1, 1)
		add(apply.Received.Event)
		add(apply.Applied)
		a.Frames = append(a.Frames, attemptFrames{bytes.Clone(r), bytes.Clone(r), bytes.Clone(worker.Before.Reply), bytes.Clone(apply.Received.Reply)})
		if outcome == 1 {
			a.Record = recordFromRequest(r)
		}
	}
	if refused {
		operation(1, 2)
		return ctx, a
	}
	operation(1, 1)
	aux(2, 100)
	event(9)
	spawn := event(10)
	spawn[163] = 42
	spawn[167] = 42
	var err error
	identity, err = deriveProcessIdentity(ctx.Bindings.Attempt, 42, binary.BigEndian.Uint64(spawn[8:]), tick, ctx.Fixture)
	if err != nil {
		t.Fatal(err)
	}
	owned := func(k uint16) []byte { r := event(k); copy(r[128:], identity[:]); r[163] = 42; return r }
	owned(11)
	operation(2, 1)
	aux(2, 100)
	event(13)
	event(14)
	event(15)[167] = 1
	aux(16, tick)
	tick += 24_000_000
	aux(17, tick)
	aux(19, tick)
	owned(23)
	owned(24) // WNOHANG returns zero before signal latch.
	owned(20)
	owned(21)
	owned(22)
	tick += 24000 // First post-signal wait is paced from the live result.
	owned(23)
	wait := owned(24)
	wait[167] = 42
	wait[179] = 9
	owned(25)
	operation(3, 1)
	return ctx, a
}

func TestOfflineAttempt(t *testing.T) {
	for _, refused := range []bool{false, true} {
		ctx, a := syntheticAttempt(t, refused)
		want := absenceRecorded
		if refused {
			want = preparationRefused
		}
		if got, err := checkAttempt(ctx, a); err != nil || got != want {
			t.Fatalf("refused=%t: got %v %v", refused, got, err)
		}
	}
}

func TestAttemptMissingAndReorderedEvents(t *testing.T) {
	for _, refuse := range []bool{true, false} {
		_, original := syntheticAttempt(t, refuse)
		for i, lane := range original.Lanes {
			for at := 0; at < len(lane); at += 256 {
				ctx, a := syntheticAttempt(t, refuse)
				raw := a.Lanes[i]
				raw = append(raw[:at], raw[at+256:]...)
				for off := at; off < len(raw); off += 256 {
					binary.BigEndian.PutUint64(raw[off+8:], uint64(off/256+1))
				}
				a.Lanes[i] = raw
				if got, err := checkAttempt(ctx, a); err == nil || got != invalidAttempt {
					t.Fatalf("omitted lane %d offset %d accepted", i, at)
				}
				if at+256 < len(lane) {
					ctx, a = syntheticAttempt(t, refuse)
					left, right := a.Lanes[i][at:at+256], a.Lanes[i][at+256:at+512]
					tmp := bytes.Clone(left)
					copy(left, right)
					copy(right, tmp)
					binary.BigEndian.PutUint64(left[8:], uint64(at/256+1))
					binary.BigEndian.PutUint64(right[8:], uint64(at/256+2))
					if got, err := checkAttempt(ctx, a); err == nil || got != invalidAttempt {
						t.Fatalf("reordered lane %d offset %d accepted", i, at)
					}
				}
			}
		}
	}
}

func TestAttemptMutations(t *testing.T) {
	for name, change := range map[string]func(*attemptCapture){
		"fixture":              func(a *attemptCapture) { a.Fixture[0]++ },
		"supervisor":           func(a *attemptCapture) { a.Supervisor[0]++ },
		"extra-frame":          func(a *attemptCapture) { a.Frames = append(a.Frames, a.Frames[0]) },
		"missing-frame":        func(a *attemptCapture) { a.Frames = a.Frames[:2] },
		"worker-received":      func(a *attemptCapture) { a.Frames[1].WorkerReceived[308]++ },
		"worker-sent":          func(a *attemptCapture) { a.Frames[1].WorkerSent[66]++ },
		"control-received":     func(a *attemptCapture) { a.Frames[0].Received[66]++ },
		"stale-record":         func(a *attemptCapture) { a.Record = recordFromRequest(a.Frames[1].Request) },
		"terminal-corrupt":     func(a *attemptCapture) { a.Record[390]++ },
		"timebase":             func(a *attemptCapture) { a.Lanes[0][39]++ },
		"binding":              func(a *attemptCapture) { a.Lanes[0][41]++ },
		"clock-regression":     func(a *attemptCapture) { binary.BigEndian.PutUint64(a.Lanes[0][272:], 1) },
		"harness-substitution": func(a *attemptCapture) { a.Lanes[2][7] = 25 },
	} {
		t.Run(name, func(t *testing.T) {
			ctx, a := syntheticAttempt(t, false)
			change(&a)
			if v, err := checkAttempt(ctx, a); err == nil || v != invalidAttempt {
				t.Fatal("mutation accepted")
			}
		})
	}
	for _, m := range []struct {
		kind   uint16
		offset int
	}{
		{2, 31}, {4, 167}, {6, 171}, {8, 181}, {10, 167}, {11, 128}, {15, 167}, {16, 31}, {17, 31}, {19, 31}, {20, 163}, {21, 128}, {22, 171}, {23, 163}, {24, 167}, {24, 179}, {25, 128}, {27, 180},
	} {
		ctx, a := syntheticAttempt(t, false)
		changed := false
		for _, raw := range a.Lanes {
			for len(raw) > 0 {
				if binary.BigEndian.Uint16(raw[6:]) == m.kind {
					raw[m.offset] ^= 1
					changed = true
					break
				}
				raw = raw[256:]
			}
		}
		if v, err := checkAttempt(ctx, a); !changed || err == nil || v != invalidAttempt {
			t.Fatalf("mutation %+v not rejected", m)
		}
	}
}

func TestAttemptClocks(t *testing.T) {
	ctx, a := syntheticAttempt(t, false)
	// The worker may observe write completion after control received the reply.
	worker := a.Lanes[1]
	binary.BigEndian.PutUint64(worker[len(worker)-256+16:], 100_000_000)
	if v, err := checkAttempt(ctx, a); err != nil || v != absenceRecorded {
		t.Fatal("unrelated worker completion ordered against control")
	}
	for _, tick := range []uint64{1, 100_000_000} {
		for r := worker; len(r) > 0; r = r[256:] {
			binary.BigEndian.PutUint64(r[16:], tick)
		}
		if v, err := checkAttempt(ctx, a); err == nil || v != invalidAttempt {
			t.Fatal("worker before request or prewrite after receipt")
		}
	}
	for _, tc := range []struct {
		kind  byte
		delta uint64
		ok    bool
	}{
		{17, 1, false}, {19, 28_776_000, true}, {19, 28_776_001, false}, {21, 23_976_000, true}, {21, 23_976_001, false}, {15, 24_000_000, false},
	} {
		ctx, a := syntheticAttempt(t, false)
		delay := false
		for raw := a.Lanes[0]; len(raw) > 0; raw = raw[256:] {
			delay = delay || raw[7] == tc.kind
			if tc.kind == 15 && raw[7] == 17 {
				break
			}
			if delay {
				binary.BigEndian.PutUint64(raw[16:], binary.BigEndian.Uint64(raw[16:])+tc.delta)
			}
		}
		shiftTerminalWorker(&a)
		if v, err := checkAttempt(ctx, a); (err == nil && v == absenceRecorded) != tc.ok {
			t.Fatalf("delay %+v: %v", tc, err)
		}
	}
	if ctx.elapsed(1, ^uint64(0), 1_000_000_000) <= 0 {
		t.Fatal("wrapped product")
	}
}

// The fixture can be cancelled before start or immediately after start.
// Control ingress supplies the action tick, never a harness timestamp.
// These fixtures shift the final control exchange as a unit. Keep its
// corresponding store, prewrite and write result at the same tick.
func shiftTerminalWorker(a *attemptCapture) {
	control := a.Lanes[0]
	tick := binary.BigEndian.Uint64(control[len(control)-256+16:])
	for r := a.Lanes[1][len(a.Lanes[1])-3*256:]; len(r) > 0; r = r[256:] {
		binary.BigEndian.PutUint64(r[16:], tick)
	}
}

func cancelledAttempt(t *testing.T, beforeStart bool) (attemptContext, attemptCapture) {
	ctx, a := syntheticAttempt(t, false)
	raw := a.Lanes[0]
	for i := 0; i < len(raw); i += 256 {
		if beforeStart && raw[i+7] == 13 {
			raw = append(raw[:i-256], raw[i+4*256:]...)
			break
		}
	}
	active := false
	for i := 0; i < len(raw); i += 256 {
		e := raw[i : i+256]
		binary.BigEndian.PutUint64(e[8:], uint64(i/256+1))
		if e[7] == 17 {
			e[7] = 12
			clear(e[24:32])
			active = true
		}
		if active {
			binary.BigEndian.PutUint64(e[16:], binary.BigEndian.Uint64(e[16:])-24_000_100+101)
		}
		if e[7] == 19 {
			binary.BigEndian.PutUint64(e[24:], 101)
		}
	}
	a.Lanes[0] = raw
	shiftTerminalWorker(&a)
	a.Cancel = append([]byte{'C', '5', 'C', 'N', 1, 1, 0, 57}, ctx.Bindings.Attempt[:]...)
	a.Cancel = append(a.Cancel, ctx.Bindings.Approval[:]...)
	a.Cancel = append(a.Cancel, ctx.Bindings.Registration[:]...)
	a.Cancel = append(a.Cancel, 1)
	return ctx, a
}
func TestCancellationStopsWithoutStartAuthority(t *testing.T) {
	for _, before := range []bool{true, false} {
		c, a := cancelledAttempt(t, before)
		if v, err := checkAttempt(c, a); err != nil || v != absenceRecorded {
			t.Fatalf("before=%t: %v", before, err)
		}
		a.Cancel[10] ^= 1
		if _, err := checkAttempt(c, a); err == nil {
			t.Fatal("wrong attempt")
		}
		a.Cancel = nil
		if _, err := checkAttempt(c, a); err == nil {
			t.Fatal("missing cancellation frame")
		}
	}
}
func TestTraceCapacity(t *testing.T) {
	for _, tc := range []struct {
		pairs, other int
		ok           bool
	}{
		{6999, 512, true}, {7000, 512, false}, {6999, 513, false}, {-1, 1, false}, {1, -1, false},
	} {
		if withinControlBudget(tc.pairs, tc.other) != tc.ok {
			t.Fatalf("budget: %+v", tc)
		}
	}
}

func TestWaitPacingAndBudget(t *testing.T) {
	for _, tc := range []struct {
		count int
		step  uint64
		ok    bool
	}{
		{2, 23999, false}, {2, 24000, true}, {1001, 24000, true}, {1002, 24000, false}, {6999, 24000, false}, {7000, 24000, false},
	} {
		ctx, a := syntheticAttempt(t, false)
		raw := a.Lanes[0]
		start := 0
		for start < len(raw) && raw[start+7] != 22 {
			start += 256
		}
		if start == len(raw) {
			t.Fatal("missing wait")
		}
		start += 256
		out := bytes.Clone(raw[:start])
		for n := 0; n < tc.count-2; n++ {
			pair := bytes.Clone(raw[start : start+512])
			clear(pair[256+164 : 256+180])
			out = append(out, pair...)
		}
		out = append(out, raw[start:]...)
		for i := start; i < len(out); i += 256 {
			index := min(1+(i-start)/512, tc.count-1)
			binary.BigEndian.PutUint64(out[i+8:], uint64(i/256+1))
			binary.BigEndian.PutUint64(out[i+16:], 24_000_100+uint64(index)*tc.step)
		}
		a.Lanes[0] = out
		shiftTerminalWorker(&a)
		v, err := checkAttempt(ctx, a)
		if (err == nil && v == absenceRecorded) != tc.ok {
			t.Fatalf("wait pacing %+v: %v", tc, err)
		}
	}
}

func TestPreSignalObservation(t *testing.T) {
	for _, change := range []string{"missing", "pid", "identity", "terminal", "errno", "failed"} {
		t.Run(change, func(t *testing.T) {
			ctx, a := syntheticAttempt(t, false)
			raw := a.Lanes[0]
			at := 0
			for at < len(raw) && raw[at+7] != 23 {
				at += 256
			}
			result := raw[at+256 : at+512]
			switch change {
			case "missing":
				raw = append(raw[:at], raw[at+512:]...)
				for i := at; i < len(raw); i += 256 {
					binary.BigEndian.PutUint64(raw[i+8:], uint64(i/256+1))
				}
				a.Lanes[0] = raw
			case "pid":
				result[163]++
			case "identity":
				result[128]++
			case "terminal":
				result[167] = 42
				result[179] = 9
			case "errno":
				result[171] = 10
			case "failed":
				binary.BigEndian.PutUint32(result[164:], ^uint32(0))
				result[171] = 10
			}
			if v, err := checkAttempt(ctx, a); err == nil || v != invalidAttempt {
				t.Fatal("unsafe signal accepted")
			}
		})
	}
}

func TestTerminalWait(t *testing.T) {
	for _, variant := range []string{"status", "pid", "errno"} {
		t.Run(variant, func(t *testing.T) {
			c, a := syntheticAttempt(t, false)
			raw := a.Lanes[0]
			for i := len(raw) - 256; i >= 0; i -= 256 {
				if raw[i+7] != 24 {
					continue
				}
				switch variant {
				case "status":
					raw[i+179] = 15
				case "pid":
					raw[i+167]++
					raw[i+179] = 0
				case "errno":
					raw[i+171] = 10
				}
				if v, err := checkAttempt(c, a); err == nil || v != invalidAttempt {
					t.Fatal("terminal substitution accepted")
				}
				return
			}
			t.Fatal("missing terminal wait")
		})
	}
}

// The scripted writer only assembles supplied observations. It never asks
// the oracle which transition to take or how the attempt should end.
type traceScript struct {
	t    *testing.T
	c    attemptContext
	a    attemptCapture
	tick uint64
	id   [32]byte
}

func script(t *testing.T) *traceScript {
	c, a := syntheticAttempt(t, false)
	x := &traceScript{t: t, c: c, tick: 100}
	x.a.Fixture, x.a.Supervisor = a.Fixture, a.Supervisor
	x.event(29)
	x.event(1)
	return x
}
func (x *traceScript) emit(raw []byte) []byte {
	l := &x.a.Lanes[raw[5]-1]
	binary.BigEndian.PutUint64(raw[8:], uint64(len(*l)/256+1))
	binary.BigEndian.PutUint64(raw[16:], x.tick)
	*l = append(*l, raw...)
	return (*l)[len(*l)-256:]
}
func (x *traceScript) event(k uint16) []byte {
	raw := eventFieldsFixture(x.t, k)
	clear(raw[24:32])
	clear(raw[72:])
	if k == 11 || k >= 20 && k <= 25 {
		copy(raw[128:], x.id[:])
		raw[163] = 42
	}
	return x.emit(raw)
}
func (x *traceScript) aux(k uint16, v uint64) { binary.BigEndian.PutUint64(x.event(k)[24:], v) }
func (x *traceScript) create() {
	x.aux(2, 100)
	x.event(9)
	e := x.event(10)
	e[163] = 42
	e[167] = 42
	id, err := deriveProcessIdentity(x.c.Bindings.Attempt, 42, binary.BigEndian.Uint64(e[8:]), x.tick, x.c.Fixture)
	if err != nil {
		x.t.Fatal(err)
	}
	x.id = id
	x.event(11)
}
func (x *traceScript) request(k byte, runner bool, disposition byte) []byte {
	r := historyRequest(x.t, k, uint64(k), k+10, 12, runner, disposition)
	if runner {
		copy(r[307:], x.id[:])
	}
	if k == 3 {
		copy(r[339:], x.id[:])
	}
	send := writeResultFixture(x.t, 3, r, 0, 397, 0)
	x.emit(send.Before.Event)
	x.emit(send.Result)
	x.a.Frames = append(x.a.Frames, attemptFrames{Request: r, WorkerReceived: bytes.Clone(r)})
	return r
}
func (x *traceScript) store(r []byte, outcome byte, site byte, delay uint64) {
	send := capturedPairFixture(x.t, 3, r, 0)
	store := bytes.Clone(send.Event)
	store[5] = 2
	if site != 0 {
		edge := bytes.Clone(store)
		edge[7] = 26
		edge[175] = site
		x.emit(edge)
	}
	now := x.tick
	x.tick += delay * 24000
	store[7] = 27
	store[180] = outcome
	x.emit(store)
	if outcome == 1 || site == 2 && outcome == 3 {
		x.a.Record = recordFromRequest(r)
	}
	if site != 4 {
		worker := writeResultFixture(x.t, 5, r, outcome, 98, 0)
		x.emit(worker.Before.Event)
		x.emit(worker.Result)
		x.a.Frames[len(x.a.Frames)-1].WorkerSent = bytes.Clone(worker.Before.Reply)
	}
	x.tick = now
}
func (x *traceScript) apply(r []byte, outcome byte) {
	pair := receivedAppliedFixture(x.t, r, outcome, 1, 1)
	x.emit(pair.Received.Event)
	x.emit(pair.Applied)
	x.a.Frames[len(x.a.Frames)-1].Received = bytes.Clone(pair.Received.Reply)
}
func (x *traceScript) write(k, outcome byte, runner bool, disposition byte) {
	r := x.request(k, runner, disposition)
	x.store(r, outcome, 0, 0)
	x.apply(r, outcome)
}
func (x *traceScript) cancel() {
	_, a := cancelledAttempt(x.t, true)
	x.a.Cancel = a.Cancel
	x.event(12)
	x.aux(19, x.tick)
}
func (x *traceScript) stop() { x.stopAfter(24000) }
func (x *traceScript) stopAfter(forceTicks uint64) {
	x.event(23)
	x.event(24)
	x.event(20)
	x.event(21)
	x.event(22)
	x.tick += forceTicks
	x.event(23)
	e := x.event(24)
	e[167] = 42
	e[179] = 9
	x.event(25)
}
func (x *traceScript) expect(want attemptVerdict) {
	x.t.Helper()
	got, err := checkAttempt(x.c, x.a)
	if got != want || (err != nil) != (want == invalidAttempt) {
		x.t.Fatalf("verdict=%d error=%v, want %d", got, err, want)
	}
}
func TestStorageDelayMatrix(t *testing.T) {
	for _, k := range []byte{2, 3} {
		for site := byte(1); site <= 4; site++ {
			for _, ms := range []uint64{0, 800, 1200, 1600} {
				t.Run(fmt.Sprintf("op%d/site%d/%dms", k, site, ms), func(t *testing.T) {
					x := script(t)
					x.c.Fault = storeFault{k, site, ms}
					x.write(1, 1, false, 0)
					x.create()
					if k == 3 {
						x.write(2, 1, true, 0)
						x.tick++
						x.cancel()
						x.stop()
					}
					r := x.request(k, true, 1)
					due := x.tick + ms*24000
					x.store(r, 1, site, ms)
					if k == 2 {
						x.cancel()
						if ms == 0 && site != 4 {
							x.apply(r, 1)
						}
						x.stop()
					}
					if site == 4 {
						x.expect(storagePending)
						x.a.Record = nil
						x.expect(invalidAttempt)
						return
					}
					if x.tick <= due {
						x.tick = due
						x.apply(r, 1)
					}
					if k == 2 {
						x.write(3, 1, true, 1)
					}
					x.expect(absenceRecorded)
					x.c.Fault.DelayMS = 799
					x.expect(invalidAttempt)
				})
			}
		}
	}
}
func TestPreparationOutcomes(t *testing.T) {
	for _, outcome := range []byte{1, 2, 3} {
		x := script(t)
		r := x.request(1, false, 0)
		x.store(r, outcome, 0, 0)
		x.tick += 24_000_000
		x.aux(2, 100)
		x.expect(storagePending)
		x.apply(r, outcome)
		x.expect(preparationRefused)
		x.create()
		x.expect(invalidAttempt)
	}
	x := script(t)
	x.write(1, 3, false, 0)
	x.expect(storageUncertain)
	x = script(t)
	x.write(1, 1, false, 0)
	x.tick += 24_000_000
	x.aux(2, 100)
	x.expect(preparationRefused)
}
func TestFailedOrUnknownWrites(t *testing.T) {
	for _, k := range []byte{2, 3} {
		for _, out := range []byte{2, 3} {
			x := script(t)
			x.write(1, 1, false, 0)
			x.create()
			if k == 2 {
				x.write(2, out, true, 0)
				x.event(18)
				x.aux(19, x.tick)
			} else {
				x.write(2, 1, true, 0)
				x.tick++
				x.cancel()
			}
			x.stop()
			if k == 2 {
				x.write(3, 1, false, 1)
			} else {
				x.write(3, out, true, 1)
			}
			x.expect(storageUncertain)
		}
	}
}

func preparedScript(t *testing.T) *traceScript {
	x := script(t)
	x.write(1, 1, false, 0)
	x.create()
	return x
}
func confirmedScript(t *testing.T) *traceScript {
	x := preparedScript(t)
	x.write(2, 1, true, 0)
	return x
}
func (x *traceScript) fatal() { x.event(18); x.aux(19, x.tick) }
func (x *traceScript) start(delay uint64) {
	x.aux(2, 100)
	x.event(13)
	at := x.tick
	x.tick += delay
	x.event(14)
	x.event(15)[167] = 1
	x.aux(16, at)
}
func TestStopWinsAndPendingBlocksPublication(t *testing.T) {
	for _, fatal := range []bool{false, true} {
		for _, order := range []string{"stop-first", "reply-first", "delayed", "overlap", "restart", "second-signal"} {
			t.Run(fmt.Sprintf("%t/%s", fatal, order), func(t *testing.T) {
				x := preparedScript(t)
				r := x.request(2, true, 0)
				x.store(r, 1, 0, 0)
				x.tick++
				if fatal {
					x.tick = 24_000_100
				}
				if order == "reply-first" {
					x.apply(r, 1)
				}
				if fatal {
					x.fatal()
				} else {
					x.cancel()
				}
				if order != "reply-first" && order != "delayed" && order != "overlap" {
					x.apply(r, 1)
				}
				if order == "restart" {
					x.start(0)
				}
				x.stop()
				if order == "delayed" {
					x.apply(r, 1)
				}
				if order == "second-signal" {
					x.event(20)
					x.event(21)
					x.event(22)
				}
				x.write(3, 1, true, 1)
				if order == "stop-first" || order == "delayed" {
					x.expect(absenceRecorded)
				} else {
					x.expect(invalidAttempt)
				}
			})
		}
	}
}

func TestWorkerBlockedAndSnapshotUncertainty(t *testing.T) {
	for _, k := range []byte{2, 3} {
		for _, site := range []byte{1, 2, 3} {
			x := preparedScript(t)
			if k == 3 {
				x.write(2, 1, true, 0)
				x.tick++
				x.cancel()
				x.stop()
			}
			x.c.Fault = storeFault{k, site, 0}
			x.c.Blocked = true
			r := x.request(k, true, 1)
			edge := capturedPairFixture(t, 3, r, 0).Event
			edge[5] = 2
			edge[7] = 26
			edge[175] = site
			x.emit(edge)
			if site >= 2 {
				x.a.Record = recordFromRequest(r)
			}
			if k == 2 {
				x.tick++
				x.cancel()
				x.stop()
			}
			x.expect(storagePending)
			x.a.ClaimedSuccess = true
			x.expect(storagePending)
			x.a.PublicCompletion = true
			x.expect(invalidAttempt)
			x.a.PublicCompletion = false
			x.a.CapacityReleased = true
			x.expect(invalidAttempt)
			x.a.CapacityReleased = false
			x.c.Blocked = false
			x.expect(invalidAttempt)
		}
	}
	x := confirmedScript(t)
	x.tick++
	x.cancel()
	x.stop()
	x.c.Fault = storeFault{3, 2, 800}
	r := x.request(3, true, 1)
	x.store(r, 3, 2, 800)
	x.tick += 800 * 24000
	x.apply(r, 3)
	x.expect(storageUncertain)
}

func TestServiceBoundaryScenarios(t *testing.T) {
	for _, before := range []bool{true, false} {
		for _, ms := range []uint64{0, 800, 1000, 1200, 1600} {
			t.Run(fmt.Sprintf("before=%t/%d", before, ms), func(t *testing.T) {
				x := confirmedScript(t)
				delta := ms * 24000
				if before {
					x.tick += delta
					delta = 0
				}
				want := absenceRecorded
				if ms < 1000 {
					x.start(delta)
					x.tick++
					x.cancel()
				} else {
					if before {
						x.aux(2, 100)
					} else {
						x.start(delta)
					}
					x.fatal()
					if !before || ms > 1000 {
						want = timingViolation
					}
				}
				x.stop()
				disposition := byte(1)
				if want == timingViolation {
					disposition = 2
				}
				x.write(3, 1, true, disposition)
				x.expect(want)
			})
		}
	}
	for _, late := range []uint64{1, 24000, 24_000_000} {
		x := confirmedScript(t)
		x.start(0)
		x.tick += 24_000_000 + late
		x.aux(17, 24_000_100)
		x.aux(19, 24_000_100)
		x.stop()
		x.write(3, 1, true, 2)
		x.expect(timingViolation)
	}
}

func TestCustodyOutcomes(t *testing.T) {
	for _, test := range []string{"natural", "ECHILD", "ESRCH", "response-lost", "competing", "disposition", "alarm"} {
		t.Run(test, func(t *testing.T) {
			x := confirmedScript(t)
			x.tick++
			x.cancel()
			x.event(23)
			e := x.event(24)
			switch test {
			case "natural", "alarm":
				e[167] = 42
				if test == "alarm" {
					e[179] = 14
				}
				x.event(25)
				x.write(3, 1, true, 1)
				if test == "alarm" {
					x.expect(invalidAttempt)
				} else {
					x.expect(naturalAbsence)
				}
			case "ECHILD":
				binary.BigEndian.PutUint32(e[164:], ^uint32(0))
				e[171] = 10
				x.expect(custodyFailure)
			case "competing", "disposition":
				x.c.ExclusiveWaiter = test != "competing"
				x.c.DefaultDisposition = test != "disposition"
				x.expect(invalidAttempt)
			default:
				x.event(20)
				x.event(21)
				result := x.event(22)
				binary.BigEndian.PutUint32(result[164:], ^uint32(0))
				result[171] = 3
				if test == "response-lost" {
					result[171] = 4
				}
				x.tick += 24000
				x.event(23)
				wait := x.event(24)
				wait[167] = 42
				if test == "response-lost" {
					wait[179] = 9
				}
				x.event(25)
				x.write(3, 1, true, 1)
				if test == "response-lost" {
					x.expect(signalUncertain)
				} else {
					x.expect(custodyFailure)
				}
			}
		})
	}
}

// Reference for one pending reply and one cancellation endpoint in the
// finite D3 simulation. These symbols are not new trace fields. A resample
// is required after EINTR but by itself does not credit a millisecond.
type pollObservation byte

const (
	waitZero pollObservation = iota
	cancelReady
	replyReady
	cancelEOF
	replyEOF
	replyError
	elapsedMillisecond
	interrupted
	resampled
)

func interruptStorm(n int) []pollObservation {
	var events []pollObservation
	for i := 0; i < n; i++ {
		events = append(events, interrupted, resampled)
	}
	return events
}
func validPollScript(events []pollObservation) bool {
	if len(events) == 0 || len(events) > 32768 {
		return false
	}
	cancel, reply, paced, sample := true, true, true, false
	waits, interrupts := 0, 0
	for _, event := range events {
		if sample && event != resampled {
			return false
		}
		switch event {
		case interrupted:
			interrupts++
			if interrupts > 512 {
				return false
			}
			sample = true
		case resampled:
			if !sample {
				return false
			}
			sample = false
		case waitZero:
			waits++
			if !paced || waits > 6999 {
				return false
			}
			paced = false
		case elapsedMillisecond:
			paced = true
		case cancelReady, cancelEOF:
			if !cancel {
				return false
			}
			cancel = false
			paced = paced || event == cancelReady
		case replyReady, replyEOF, replyError:
			if !reply {
				return false
			}
			reply = false
			paced = paced || event == replyReady
		default:
			return false
		}
	}
	return !sample
}

func TestD1FrozenInputsAndCausality(t *testing.T) {
	t.Run("false waiter", func(t *testing.T) {
		c, a := syntheticAttempt(t, false)
		c.ExclusiveWaiter = false
		if _, err := checkAttempt(c, a); err == nil {
			t.Fatal("accepted competing waiter")
		}
	})
	t.Run("changed disposition", func(t *testing.T) {
		c, a := syntheticAttempt(t, false)
		c.DefaultDisposition = false
		if _, err := checkAttempt(c, a); err == nil {
			t.Fatal("changed disposition")
		}
	})
	t.Run("preparation cancelled", func(t *testing.T) {
		x := script(t)
		r := x.request(1, false, 0)
		x.store(r, 1, 0, 0)
		x.cancel()
		x.apply(r, 1)
		x.expect(preparationRefused)
		x = script(t)
		x.write(1, 1, false, 0)
		x.cancel()
		x.expect(invalidAttempt)
	})
	t.Run("control delay lower bound", func(t *testing.T) {
		x := preparedScript(t)
		x.c.Fault = storeFault{2, 1, 800}
		r := x.request(2, true, 0)
		x.store(r, 1, 1, 800)
		x.apply(r, 1)
		x.start(0)
		x.tick++
		x.cancel()
		x.stop()
		x.tick += 800 * 24000
		x.write(3, 1, true, 1)
		x.expect(invalidAttempt)
	})
	t.Run("start same tick as pending cancel", func(t *testing.T) {
		x := confirmedScript(t)
		x.start(0)
		x.cancel()
		x.stop()
		x.write(3, 1, true, 1)
		x.expect(invalidAttempt)
	})
	t.Run("late spawn", func(t *testing.T) {
		x := script(t)
		x.write(1, 1, false, 0)
		x.aux(2, 100)
		x.event(9)
		x.tick += 24_000_001
		e := x.event(10)
		e[163] = 42
		e[167] = 42
		var err error
		x.id, err = deriveProcessIdentity(x.c.Bindings.Attempt, 42, binary.BigEndian.Uint64(e[8:]), x.tick, x.c.Fixture)
		if err != nil {
			t.Fatal(err)
		}
		x.event(11)
		x.fatal()
		x.stop()
		r := historyRequest(t, 3, 2, 13, 12, false, 2)
		copy(r[339:], x.id[:])
		send := writeResultFixture(t, 3, r, 0, 397, 0)
		x.emit(send.Before.Event)
		x.emit(send.Result)
		x.a.Frames = append(x.a.Frames, attemptFrames{Request: r, WorkerReceived: bytes.Clone(r)})
		x.store(r, 1, 0, 0)
		x.apply(r, 1)
		x.expect(timingViolation)
	})
}

// d1Counterexamples returns complete captures, including sidecars, for the
// restoration corpus. Re-number structural edits so a gap alone cannot cause
// rejection. None of these synthetic caller claims may supply authority.
func d1Counterexamples(t *testing.T) map[string]*traceScript {
	cases := make(map[string]*traceScript)
	baseline := func(name string) *traceScript {
		c, a := syntheticAttempt(t, false)
		x := &traceScript{t: t, c: c, a: a}
		cases[name] = x
		return x
	}
	find := func(x *traceScript, kind byte, last bool) int {
		n := -1
		for i := 0; i < len(x.a.Lanes[0]); i += 256 {
			if x.a.Lanes[0][i+7] == kind {
				n = i
				if !last {
					break
				}
			}
		}
		if n < 0 {
			t.Fatal("missing event", kind)
		}
		return n
	}
	splice := func(x *traceScript, i, remove int, extra []byte) {
		r := x.a.Lanes[0]
		newLane := append(bytes.Clone(r[:i]), extra...)
		newLane = append(newLane, r[i+remove:]...)
		for j := 0; j < len(newLane); j += 256 {
			binary.BigEndian.PutUint64(newLane[j+8:], uint64(j/256+1))
		}
		x.a.Lanes[0] = newLane
	}
	x := script(t)
	cases["preparation-bypass"] = x
	prep := x.request(1, false, 0)
	x.store(prep, 1, 0, 0)
	x.create()
	x.write(2, 1, true, 0)
	x.tick++
	x.cancel()
	x.stop()
	x.write(3, 1, true, 1)
	x = baseline("missing-preparation")
	splice(x, find(x, 3, false), 4*256, nil)
	x = baseline("second-signal")
	i := find(x, 20, false)
	splice(x, i, 0, x.a.Lanes[0][i:i+3*256])
	x = baseline("forged-absence")
	x.a.Lanes[0][find(x, 25, false)+128] ^= 1
	x = baseline("missing-live-probe")
	splice(x, find(x, 23, false), 512, nil)
	x = baseline("terminal-before-absence")
	i = find(x, 25, false)
	raw := x.a.Lanes[0]
	splice(x, i, 5*256, append(bytes.Clone(raw[i+256:]), raw[i:i+256]...))
	x = baseline("candidate-substitution")
	x.a.Frames[1].WorkerReceived[308] ^= 1
	x = baseline("stale-setup")
	for _, k := range []byte{15, 16} {
		binary.BigEndian.PutUint64(x.a.Lanes[0][find(x, k, false)+16:], 24_000_100)
	}
	x = baseline("late-wall")
	i = find(x, 17, false)
	for j := i; j < len(x.a.Lanes[0]); j += 256 {
		p := x.a.Lanes[0][j+16:]
		binary.BigEndian.PutUint64(p, binary.BigEndian.Uint64(p)+1)
	}
	x = baseline("rounded-force")
	i = find(x, 21, false)
	for j := i; j < len(x.a.Lanes[0]); j += 256 {
		p := x.a.Lanes[0][j+16:]
		binary.BigEndian.PutUint64(p, binary.BigEndian.Uint64(p)+23_976_001)
	}
	x = baseline("restarted-action")
	i = find(x, 19, false)
	binary.BigEndian.PutUint64(x.a.Lanes[0][i+24:], 24_000_101)
	for j := i; j < len(x.a.Lanes[0]); j += 256 {
		p := x.a.Lanes[0][j+16:]
		binary.BigEndian.PutUint64(p, binary.BigEndian.Uint64(p)+1)
	}
	baseline("release").a.CapacityReleased = true
	x = baseline("unpaced")
	i = find(x, 23, true)
	binary.BigEndian.PutUint64(x.a.Lanes[0][i+16:], 24_024_099)
	baseline("completion").a.PublicCompletion = true
	baseline("mixed-clock").a.Lanes[1][39]++
	baseline("trace-fault").a.Lanes[2][7] = 28
	x = baseline("harness-absence")
	x.a.Lanes[0][find(x, 25, false)+5] = 3
	x = baseline("forged-success")
	x.a.ClaimedSuccess = true
	x.a.Record = nil
	for _, name := range []string{"stop-waits-on-store", "overlap", "reply-first", "late-start", "duplicate-reply"} {
		x := preparedScript(t)
		cases[name] = x
		r := x.request(2, true, 0)
		x.store(r, 1, 0, 0)
		x.tick++
		if name == "reply-first" {
			x.apply(r, 1)
		}
		x.cancel()
		if name == "stop-waits-on-store" {
			x.tick += 800 * 24000
		}
		if name != "overlap" && name != "reply-first" {
			x.apply(r, 1)
		}
		if name == "duplicate-reply" {
			x.apply(r, 1)
		}
		if name == "late-start" {
			x.start(0)
		}
		x.stop()
		x.write(3, 1, true, 1)
	}
	return cases
}
func TestD1Counterexamples(t *testing.T) {
	for name, x := range d1Counterexamples(t) {
		t.Run(name, func(t *testing.T) {
			if v, err := checkAttempt(x.c, x.a); err == nil || v != invalidAttempt {
				t.Fatalf("restoration accepted: %d", v)
			}
		})
	}
}
func TestD1TransportFailures(t *testing.T) {
	for _, k := range []byte{4, 6, 15} {
		for _, res := range []struct{ n, errno int32 }{{0, 0}, {-1, 35}, {-1, 32}, {2, 0}, {398, 0}, {1, 32}} {
			c, a := syntheticAttempt(t, false)
			lane := a.Lanes[0]
			if k == 6 {
				lane = a.Lanes[1]
			}
			for len(lane) > 0 && lane[7] != k {
				lane = lane[256:]
			}
			binary.BigEndian.PutUint32(lane[164:], uint32(res.n))
			binary.BigEndian.PutUint32(lane[168:], uint32(res.errno))
			if v, err := checkAttempt(c, a); err == nil || v != invalidAttempt {
				t.Fatalf("kind %d %+v", k, res)
			}
		}
	}
}

func TestPendingCleanupTiming(t *testing.T) {
	for _, k := range []byte{2, 3} {
		for site := byte(1); site <= 4; site++ {
			for _, action := range []bool{false, true} {
				for _, extra := range []uint64{0, 1, 24000} {
					t.Run(fmt.Sprintf("op%d/site%d/action=%t/extra%d", k, site, action, extra), func(t *testing.T) {
						x := preparedScript(t)
						x.c.Fault = storeFault{k, site, 0}
						x.c.Blocked = site != 4
						pending := func(disposition byte) {
							r := x.request(k, true, disposition)
							if site == 4 {
								x.store(r, 1, 4, 0)
								return
							}
							edge := capturedPairFixture(t, 3, r, 0).Event
							edge[5], edge[7], edge[175] = 2, 26, site
							x.emit(edge)
							if site >= 2 {
								x.a.Record = recordFromRequest(r)
							}
						}
						if k == 2 {
							pending(1)
						} else {
							x.write(2, 1, true, 0)
						}
						x.tick++
						x.cancel()
						// At 125/3 ns per tick, isolate each bound while the other holds.
						if action {
							x.tick += 1199*24000 + extra
							x.stop()
						} else {
							x.stopAfter(1000*24000 + extra)
						}
						disposition, want := byte(1), storagePending
						if extra != 0 {
							disposition, want = 2, storagePendingLate
						}
						if k == 3 {
							pending(disposition)
						}
						x.expect(want)
						x.a.CapacityReleased = true
						x.expect(invalidAttempt)
					})
				}
			}
		}
	}
}

func TestAdmissionCancellationTie(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset uint64
		want   attemptVerdict
	}{
		{"same-tick", 0, invalidAttempt},
		{"next-tick", 1, absenceRecorded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := confirmedScript(t)
			x.tick++ // Separate identity settlement from the admission decision.
			x.start(0)
			x.tick += tc.offset
			x.cancel()
			x.stop()
			x.write(3, 1, true, 1)
			x.expect(tc.want)
		})
	}
}
