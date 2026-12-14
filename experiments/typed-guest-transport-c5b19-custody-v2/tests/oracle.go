// This package is a read-only, offline experiment oracle. It has no process,
// signal, wait, or live transport authority.
package oracle

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/big"
	"math/bits"
)

type cancelBindings struct {
	Attempt      [16]byte
	Approval     [16]byte
	Registration [16]byte
}

var errCancellationFrame = errors.New("C5B19_CANCEL_FRAME")

// validateCancellationFrame accepts only the one exact harness event frozen
// in the Gate-2 packet. Matching a PID, path, timestamp, or substitute binding
// is intentionally not an option.
func validateCancellationFrame(frame []byte, frozen cancelBindings) error {
	if frozen.Attempt == [16]byte{} || frozen.Approval == [16]byte{} ||
		frozen.Registration == [16]byte{} || frozen.Attempt == frozen.Approval ||
		frozen.Attempt == frozen.Registration || frozen.Approval == frozen.Registration {
		return errCancellationFrame
	}
	if len(frame) != 57 || !bytes.Equal(frame[:8], []byte{'C', '5', 'C', 'N', 1, 1, 0, 57}) ||
		!bytes.Equal(frame[8:24], frozen.Attempt[:]) ||
		!bytes.Equal(frame[24:40], frozen.Approval[:]) ||
		!bytes.Equal(frame[40:56], frozen.Registration[:]) || frame[56] != 1 {
		return errCancellationFrame
	}
	return nil
}

var errProcessObservation = errors.New("C5B19_PROCESS_OBSERVATION")

// deriveProcessIdentity is an offline binding calculation only. Its digest
// does not grant PID-targeting or signal authority; that requires exact live
// same-parent custody and an exclusive unreaped child in the Supervisor.
func deriveProcessIdentity(attempt [16]byte, pid uint32, sequence, tick uint64, fixtureDigest [32]byte) ([32]byte, error) {
	if attempt == [16]byte{} || pid == 0 || pid > 1<<31-1 || sequence == 0 || tick == 0 || fixtureDigest == [32]byte{} {
		return [32]byte{}, errProcessObservation
	}
	var fields [20]byte
	binary.BigEndian.PutUint32(fields[0:4], pid)
	binary.BigEndian.PutUint64(fields[4:12], sequence)
	binary.BigEndian.PutUint64(fields[12:20], tick)
	hash := sha256.New()
	hash.Write([]byte("capsule.c5b19.process-identity/v1\x00"))
	hash.Write(attempt[:])
	hash.Write(fields[:])
	hash.Write(fixtureDigest[:])
	var identity [32]byte
	copy(identity[:], hash.Sum(nil))
	return identity, nil
}

type obligationBindings struct {
	Installation [16]byte
	TrustEpoch   [32]byte
	Supervisor   [32]byte
	Attempt      [16]byte
	Approval     [16]byte
	Registration [16]byte
	Plan         [32]byte
	Profile      [32]byte
	Runner       [32]byte
	Preparation  [16]byte
}

var errObligationBinding = errors.New("C5B19_OBLIGATION_BINDING")

// encodeObligationPreimage builds the immutable, cleanup-only v1 obligation
// preimage. Changing policy, trigger mask or bindings requires a new packet.
func encodeObligationPreimage(b obligationBindings) ([]byte, error) {
	ids := [5][16]byte{b.Installation, b.Attempt, b.Approval, b.Registration, b.Preparation}
	digests := [5][32]byte{b.TrustEpoch, b.Supervisor, b.Plan, b.Profile, b.Runner}
	for i, id := range ids {
		if id == [16]byte{} {
			return nil, errObligationBinding
		}
		for j := 0; j < i; j++ {
			if id == ids[j] {
				return nil, errObligationBinding
			}
		}
	}
	for i, digest := range digests {
		if digest == [32]byte{} {
			return nil, errObligationBinding
		}
		for j := 0; j < i; j++ {
			if digest == digests[j] {
				return nil, errObligationBinding
			}
		}
	}
	preimage := make([]byte, 0, 295)
	preimage = append(preimage, []byte("capsule.c5b19.obligation/v1\x00")...)
	preimage = append(preimage, 0, 1)
	preimage = append(preimage, b.Installation[:]...)
	preimage = append(preimage, b.TrustEpoch[:]...)
	preimage = append(preimage, b.Supervisor[:]...)
	preimage = append(preimage, b.Attempt[:]...)
	preimage = append(preimage, b.Approval[:]...)
	preimage = append(preimage, b.Registration[:]...)
	preimage = append(preimage, b.Plan[:]...)
	preimage = append(preimage, b.Profile[:]...)
	preimage = append(preimage, b.Runner[:]...)
	preimage = append(preimage, b.Preparation[:]...)
	var clocks [24]byte
	binary.BigEndian.PutUint64(clocks[0:8], 1000)
	binary.BigEndian.PutUint64(clocks[8:16], 1000)
	binary.BigEndian.PutUint64(clocks[16:24], 1200)
	preimage = append(preimage, clocks[:]...)
	preimage = append(preimage, 0x07)
	return preimage, nil
}

var errWire = errors.New("C5B19_WIRE")

// wireOperation is a copied, structurally valid candidate, not a pending-write
// capability or evidence of storage confirmation. It deliberately has no
// control-state, process, completion or capacity methods.
type wireOperation struct {
	Bindings   obligationBindings
	Obligation [32]byte
	Operation  [16]byte
	Generation uint64
	Kind       byte
	Candidate  [68]byte
}

func decodeRequest(frame []byte, frozen obligationBindings) (wireOperation, error) {
	if len(frame) != 397 || !bytes.Equal(frame[:8], []byte{'C', '5', '1', '9', 1, 1, 1, 141}) {
		return wireOperation{}, errWire
	}
	return decodeWireFields(frame[8:248], frame[248:280], frame[280:296], frame[296:304], frame[304], frame[305:373], frame[373:397], frozen)
}

func decodeRecord(record []byte, frozen obligationBindings) (wireOperation, error) {
	if len(record) != 395 || !bytes.Equal(record[:6], []byte{'C', '5', 'R', '1', 0, 1}) {
		return wireOperation{}, errWire
	}
	return decodeWireFields(record[6:246], record[246:278], record[310:326], record[302:310], record[326], record[327:395], record[278:302], frozen)
}

// Only the fixed-size decoders call this helper. Comparing against the frozen
// immutable preimage validates all bindings, the exact clock policy and the
// immutable obligation digest before accepting any operation fields.
func decodeWireFields(bindings, obligation, operation, generation []byte, kind byte, candidate, policy []byte, frozen obligationBindings) (wireOperation, error) {
	preimage, err := encodeObligationPreimage(frozen)
	if err != nil || !bytes.Equal(bindings, preimage[30:270]) || !bytes.Equal(policy, preimage[270:294]) {
		return wireOperation{}, errWire
	}
	digest := sha256.Sum256(preimage)
	if !bytes.Equal(obligation, digest[:]) {
		return wireOperation{}, errWire
	}
	value := wireOperation{Bindings: frozen, Obligation: digest, Generation: binary.BigEndian.Uint64(generation), Kind: kind}
	copy(value.Operation[:], operation)
	copy(value.Candidate[:], candidate)
	if value.Operation == [16]byte{} || value.Generation == 0 || value.Generation > 1<<53-1 || !validWireCandidate(kind, value.Candidate) {
		return wireOperation{}, errWire
	}
	if (kind == 1 && value.Operation != frozen.Preparation) || (kind != 1 && value.Operation == frozen.Preparation) {
		return wireOperation{}, errWire
	}
	// Freshness, exact predecessor generation and custody require the separate
	// stateful model. Structural decoding makes no claim about those relations.
	return value, nil
}

func validWireCandidate(kind byte, candidate [68]byte) bool {
	if candidate[0] != 1 || candidate[1] > 1 || candidate[66] > 1 || candidate[67] > 2 {
		return false
	}
	runner := [32]byte(candidate[2:34])
	absence := [32]byte(candidate[34:66])
	if (candidate[1] == 1) != (runner != [32]byte{}) {
		return false
	}
	switch kind {
	case 1:
		return candidate == [68]byte{1}
	case 2:
		return candidate[1] == 1 && absence == [32]byte{} && candidate[66] == 0 && candidate[67] == 0
	case 3:
		// Identity publication may have failed before authoritative absence. Such
		// terminal evidence has a zero runner identity but a nonzero absence identity.
		return candidate[66] == 1 && candidate[67] != 0 && absence != [32]byte{} && (candidate[1] == 0 || runner == absence)
	default:
		return false
	}
}

func validateRecordForRequest(record, request []byte, frozen obligationBindings) error {
	req, err := decodeRequest(request, frozen)
	if err != nil {
		return err
	}
	rec, err := decodeRecord(record, frozen)
	if err != nil {
		return err
	}
	if req != rec {
		return errWire
	}
	return nil
}

// validateReply checks wire correspondence only. Even a confirmed outcome does
// not establish fsync/rename success, live custody, start or release authority.
func validateReply(reply, request []byte, frozen obligationBindings) (byte, error) {
	req, err := decodeRequest(request, frozen)
	if err != nil {
		return 0, err
	}
	if len(reply) != 98 || !bytes.Equal(reply[:8], []byte{'C', '5', '1', '9', 1, 2, 0, 98}) ||
		!bytes.Equal(reply[8:24], req.Operation[:]) || binary.BigEndian.Uint64(reply[24:32]) != req.Generation || reply[32] != req.Kind {
		return 0, errWire
	}
	requestHash := sha256.Sum256(request[8:])
	if !bytes.Equal(reply[33:65], requestHash[:]) {
		return 0, errWire
	}
	outcome := reply[65]
	var expectedDigest [32]byte
	switch outcome {
	case 1:
		// The validated request's exact fields are reordered into the frozen record
		// schema; no struct serialization, native padding or extra authority fields.
		var record [395]byte
		copy(record[:6], []byte{'C', '5', 'R', '1', 0, 1})
		copy(record[6:246], request[8:248])
		copy(record[246:278], req.Obligation[:])
		copy(record[278:302], request[373:397])
		binary.BigEndian.PutUint64(record[302:310], req.Generation)
		copy(record[310:326], req.Operation[:])
		record[326] = req.Kind
		copy(record[327:395], req.Candidate[:])
		expectedDigest = sha256.Sum256(record[:])
	case 2, 3:
		// Failed/indeterminate bytes remain uncertainty, including after a record
		// became present. Never promote presence to confirmed publication.
	default:
		return 0, errWire
	}
	if !bytes.Equal(reply[66:98], expectedDigest[:]) {
		return 0, errWire
	}
	return outcome, nil
}

var errWriteHistory = errors.New("C5B19_WRITE_HISTORY")

type writeSettlement struct {
	Operation wireOperation
	Outcome   byte
}

// All snapshot fields are values. Confirmed is an offline claimed write fact;
// it supplies no custody, timing, start, completion or capacity authority.
type writeHistorySnapshot struct {
	Pending            bool
	PendingOperation   wireOperation
	LastSettledPresent bool
	LastSettled        writeSettlement
	Confirmed          [68]byte
}

// writeHistory is bounded to one synthetic attempt and its three possible writes.
// It is not the control model, a store, or a live Supervisor. There is no reset,
// record-loading, timeout or implicit settlement path.
type writeHistory struct {
	initialized    bool
	frozen         obligationBindings
	state          writeHistorySnapshot
	pendingRequest [397]byte
	usedIDs        [3][16]byte
	usedCount      uint8
	attempted      [4]bool
	runnerAttempt  [32]byte
}

func newWriteHistory(frozen obligationBindings) (*writeHistory, error) {
	if _, err := encodeObligationPreimage(frozen); err != nil {
		return nil, errWriteHistory
	}
	return &writeHistory{initialized: true, frozen: frozen}, nil
}

func (h *writeHistory) snapshot() writeHistorySnapshot {
	if h == nil {
		return writeHistorySnapshot{}
	}
	return h.state
}

// begin records one submitted byte candidate, not permission to submit an actual
// operation. Every refusal leaves all accepted history and pending bytes intact.
func (h *writeHistory) begin(request []byte) error {
	if h == nil || !h.initialized {
		return errWriteHistory
	}
	if h.state.Pending {
		return errWriteHistory
	}
	op, err := decodeRequest(request, h.frozen)
	if err != nil {
		return errWriteHistory
	}
	nextGeneration := uint64(1)
	if h.state.LastSettledPresent {
		nextGeneration = h.state.LastSettled.Operation.Generation + 1
	}
	if op.Generation != nextGeneration {
		return errWriteHistory
	}
	if h.usedCount >= 3 || h.attempted[op.Kind] || h.attempted[3] {
		return errWriteHistory
	}
	for _, used := range h.usedIDs[:h.usedCount] {
		if op.Operation == used {
			return errWriteHistory
		}
	}
	if op.Kind == 1 {
		if h.usedCount != 0 {
			return errWriteHistory
		}
	} else if h.state.Confirmed[0] != 1 {
		return errWriteHistory
	}
	if op.Kind == 3 {
		// Preserve the exact prepared/confirmed-runner prefix, including uncertainty
		// after runner publication failed. The request parser checks terminal shape.
		if !bytes.Equal(op.Candidate[:34], h.state.Confirmed[:34]) {
			return errWriteHistory
		}
		// An attempted runner's identity remains the sole modeled process even when
		// its publication was uncertain. Skipping runner publication has no observed
		// process identity here; a future trace/control model must establish custody.
		if h.attempted[2] && [32]byte(op.Candidate[34:66]) != h.runnerAttempt {
			return errWriteHistory
		}
	}
	// No state mutation occurs until every structural/history check has passed.
	h.usedIDs[h.usedCount] = op.Operation
	h.usedCount++
	h.attempted[op.Kind] = true
	if op.Kind == 2 {
		h.runnerAttempt = [32]byte(op.Candidate[2:34])
	}
	copy(h.pendingRequest[:], request)
	h.state.Pending = true
	h.state.PendingOperation = op
	return nil
}

// applyReply represents a simulated accepted control application, not worker
// arrival or observed fsync. It matches only the privately copied pending request;
// callers cannot substitute request/candidate/record bytes at settlement time.
func (h *writeHistory) applyReply(reply []byte) error {
	if h == nil || !h.initialized || !h.state.Pending {
		return errWriteHistory
	}
	outcome, err := validateReply(reply, h.pendingRequest[:], h.frozen)
	if err != nil {
		return errWriteHistory
	}
	pending := h.state.PendingOperation
	h.state.LastSettledPresent = true
	h.state.LastSettled = writeSettlement{Operation: pending, Outcome: outcome}
	if outcome == 1 {
		h.state.Confirmed = pending.Candidate
	}
	h.state.Pending = false
	h.state.PendingOperation = wireOperation{}
	h.pendingRequest = [397]byte{}
	return nil
}

var errEventEnvelope = errors.New("C5B19_EVENT_ENVELOPE")

// eventEnvelope is a copied syntactic record, not a semantically valid event or
// case verdict. Kind-specific fields, lane ownership, frame pairing, causality
// and timing still require the future full oracle. In particular, decoding a
// trace-fault or containment event never makes it passing Supervisor evidence.
type eventEnvelope struct {
	Lane              byte
	Kind              uint16
	Sequence          uint64
	Tick              uint64
	AuxiliaryTick     uint64
	Numerator         uint32
	Denominator       uint32
	BindingDigest     [32]byte
	Operation         [16]byte
	Generation        uint64
	RequestDigest     [32]byte
	ProcessIdentity   [32]byte
	PID               uint32
	SyscallResult     int32
	Errno             int32
	Flags             uint32
	WaitStatus        uint32
	Outcome           byte
	ApplicationResult byte
	RecordDigest      [32]byte
	CandidateDigest   [32]byte
}

func decodeEventEnvelope(raw []byte, frozen obligationBindings, numer, denom uint32) (eventEnvelope, error) {
	if len(raw) != 256 || !bytes.Equal(raw[:5], []byte{'C', '5', 'E', 'V', 1}) ||
		raw[5] < 1 || raw[5] > 3 || numer == 0 || denom == 0 {
		return eventEnvelope{}, errEventEnvelope
	}
	kind := binary.BigEndian.Uint16(raw[6:8])
	if kind < 1 || kind > 29 || raw[180] > 3 || raw[181] > 2 ||
		binary.BigEndian.Uint32(raw[32:36]) != numer || binary.BigEndian.Uint32(raw[36:40]) != denom ||
		[10]byte(raw[246:256]) != [10]byte{} {
		return eventEnvelope{}, errEventEnvelope
	}
	preimage, err := encodeObligationPreimage(frozen)
	if err != nil {
		return eventEnvelope{}, errEventEnvelope
	}
	// The event binds only the packet's exact 240-byte Bindings, excluding the
	// obligation's domain/version, clock policy and trigger mask.
	bindingDigest := sha256.Sum256(preimage[30:270])
	if [32]byte(raw[40:72]) != bindingDigest {
		return eventEnvelope{}, errEventEnvelope
	}
	return eventEnvelope{
		Lane: raw[5], Kind: kind,
		Sequence: binary.BigEndian.Uint64(raw[8:16]), Tick: binary.BigEndian.Uint64(raw[16:24]),
		AuxiliaryTick: binary.BigEndian.Uint64(raw[24:32]), Numerator: numer, Denominator: denom,
		BindingDigest: bindingDigest, Operation: [16]byte(raw[72:88]),
		Generation: binary.BigEndian.Uint64(raw[88:96]), RequestDigest: [32]byte(raw[96:128]),
		ProcessIdentity: [32]byte(raw[128:160]), PID: binary.BigEndian.Uint32(raw[160:164]),
		SyscallResult: int32(binary.BigEndian.Uint32(raw[164:168])), Errno: int32(binary.BigEndian.Uint32(raw[168:172])),
		Flags: binary.BigEndian.Uint32(raw[172:176]), WaitStatus: binary.BigEndian.Uint32(raw[176:180]),
		Outcome: raw[180], ApplicationResult: raw[181],
		RecordDigest: [32]byte(raw[182:214]), CandidateDigest: [32]byte(raw[214:246]),
	}, nil
}

// validateLaneEnvelope checks only finite framing and common fields. The trusted
// caller supplies firstSequence because Gate2 does not freeze a writer origin;
// it is never inferred from untrusted records. Success cannot prove capture
// completeness, correct kind ownership or any causal/timing/lifecycle claim.
// No history is settled and no watermark is shared with another invocation/lane.
func validateLaneEnvelope(raw []byte, expectedLane byte, firstSequence uint64, frozen obligationBindings, numer, denom uint32) error {
	var capacity int
	switch expectedLane {
	case 1:
		capacity = 32768
	case 2:
		capacity = 1024
	case 3:
		capacity = 64
	default:
		return errEventEnvelope
	}
	if len(raw) == 0 || len(raw)%256 != 0 || len(raw)/256 > capacity {
		return errEventEnvelope
	}
	count := len(raw) / 256
	if uint64(count-1) > ^uint64(0)-firstSequence {
		return errEventEnvelope
	}
	var previousTick uint64
	for index := 0; index < count; index++ {
		event, err := decodeEventEnvelope(raw[index*256:(index+1)*256], frozen, numer, denom)
		if err != nil || event.Lane != expectedLane || event.Sequence != firstSequence+uint64(index) {
			return errEventEnvelope
		}
		if expectedLane == 1 && index > 0 && event.Tick < previousTick {
			return errEventEnvelope
		}
		previousTick = event.Tick
	}
	return nil
}

var errEventFields = errors.New("C5B19_EVENT_FIELDS")

type eventFieldMask uint16

const (
	fieldAuxiliary eventFieldMask = 1 << iota
	fieldOperation
	fieldGeneration
	fieldRequest
	fieldIdentity
	fieldPID
	fieldResult
	fieldErrno
	fieldSite
	fieldWaitStatus
	fieldOutcome
	fieldApplication
	fieldRecord
	fieldCandidate

	tupleFields    = fieldOperation | fieldGeneration | fieldRequest | fieldCandidate
	identityFields = fieldIdentity | fieldPID
	syscallFields  = fieldResult | fieldErrno
	replyFields    = fieldOutcome | fieldRecord
)

// decodeEventFields opts into the table-defined local shapes after common
// envelope validation. It does not check lane sequences, sidecars, causal pairs,
// syscall semantics, terminal wait status, timing or any actual lifecycle fact.
// Kind29 supports only the payload-free subset; the optional harness identity
// mapping remains unspecified. Kind8 supports complete represented replies for
// both decisions, not arbitrary malformed-reply diagnostic encodings.
func decodeEventFields(raw []byte, frozen obligationBindings, numer, denom uint32) (eventEnvelope, error) {
	event, err := decodeEventEnvelope(raw, frozen, numer, denom)
	if err != nil {
		return eventEnvelope{}, err
	}
	// Lane zero means any known lane, solely for the lane-local trace-fault kind.
	// Unlisted non-common fields are forbidden, even when their values would be
	// meaningful for another kind. No successful return is a trace/case verdict.
	shapes := [30]struct {
		lane   byte
		fields eventFieldMask
	}{
		1:  {1, 0},                                                // endpoint-created
		2:  {1, fieldAuxiliary},                                   // setup-check
		3:  {1, tupleFields},                                      // write-request
		4:  {1, tupleFields | syscallFields},                      // request-write-result
		5:  {2, tupleFields | replyFields},                        // worker-reply
		6:  {2, tupleFields | syscallFields | replyFields},        // worker-reply-write-result
		7:  {1, tupleFields | replyFields},                        // control-reply-received
		8:  {1, tupleFields | replyFields | fieldApplication},     // control-reply-applied
		9:  {1, 0},                                                // spawn-call
		10: {1, fieldPID | syscallFields},                         // spawn-result
		11: {1, identityFields},                                   // identity-frozen
		12: {1, 0},                                                // cancel-ingress
		13: {1, 0},                                                // start-admission
		14: {1, 0},                                                // start-token-call
		15: {1, syscallFields},                                    // start-token-result
		16: {1, fieldAuxiliary},                                   // start-post-service
		17: {1, fieldAuxiliary},                                   // wall-service
		18: {1, 0},                                                // fatal-service
		19: {1, fieldAuxiliary},                                   // stop-latch
		20: {1, identityFields},                                   // signal-latch
		21: {1, identityFields},                                   // signal-call
		22: {1, identityFields | syscallFields},                   // signal-result
		23: {1, identityFields},                                   // wait-call
		24: {1, identityFields | syscallFields | fieldWaitStatus}, // wait-result
		25: {1, identityFields},                                   // absence (status belongs to24)
		26: {2, tupleFields | fieldSite},                          // store-edge
		27: {2, tupleFields | fieldOutcome},                       // store-outcome: no record digest
		28: {0, 0},                                                // lane-local trace-fault
		29: {3, 0},                                                // payload-free harness-containment
	}
	shape := shapes[event.Kind] // envelope already closed the kind range to1–29
	if shape.lane != 0 && event.Lane != shape.lane {
		return eventEnvelope{}, errEventFields
	}
	var present eventFieldMask
	for _, field := range [...]struct {
		mask    eventFieldMask
		nonzero bool
	}{
		{fieldAuxiliary, event.AuxiliaryTick != 0},
		{fieldOperation, event.Operation != [16]byte{}},
		{fieldGeneration, event.Generation != 0},
		{fieldRequest, event.RequestDigest != [32]byte{}},
		{fieldIdentity, event.ProcessIdentity != [32]byte{}},
		{fieldPID, event.PID != 0},
		{fieldResult, event.SyscallResult != 0},
		{fieldErrno, event.Errno != 0},
		{fieldSite, event.Flags != 0},
		{fieldWaitStatus, event.WaitStatus != 0},
		{fieldOutcome, event.Outcome != 0},
		{fieldApplication, event.ApplicationResult != 0},
		{fieldRecord, event.RecordDigest != [32]byte{}},
		{fieldCandidate, event.CandidateDigest != [32]byte{}},
	} {
		if field.nonzero {
			present |= field.mask
		}
	}
	if present & ^shape.fields != 0 {
		return eventEnvelope{}, errEventFields
	}
	if shape.fields&tupleFields != 0 &&
		(present&tupleFields != tupleFields || event.Generation > 1<<53-1) {
		return eventEnvelope{}, errEventFields
	}
	if event.PID > 1<<31-1 || (shape.fields&fieldIdentity != 0 && present&identityFields != identityFields) {
		return eventEnvelope{}, errEventFields
	}
	if (shape.fields&fieldOutcome != 0 && event.Outcome == 0) ||
		(shape.fields&fieldApplication != 0 && event.ApplicationResult == 0) {
		return eventEnvelope{}, errEventFields
	}
	if shape.fields&fieldRecord != 0 && (event.Outcome == 1) != (event.RecordDigest != [32]byte{}) {
		return eventEnvelope{}, errEventFields
	}
	if shape.fields&fieldSite != 0 && (event.Flags < 1 || event.Flags > 4) {
		return eventEnvelope{}, errEventFields
	}
	// A zero status is representable. Nonzero status requires a matching target
	// return, but this neither interprets Darwin status bits nor proves absence.
	if event.WaitStatus != 0 && event.SyscallResult != int32(event.PID) {
		return eventEnvelope{}, errEventFields
	}
	return event, nil
}

var errCapturedFrame = errors.New("C5B19_CAPTURED_FRAME")

// capturedFramePair is an in-memory selection, not a serialized sidecar format.
// For kind3, Request is the captured control request and Reply must be empty.
// For kinds5/7, Request is decoding context, not proof of worker receipt or a
// captured kind3 event. The caller owns these bytes; validation retains none.
type capturedFramePair struct {
	Event   []byte
	Request []byte
	Reply   []byte
}

// validateCapturedFrame checks represented well-formed bytes only. Success is
// not control application, durable publication, a passing trace or authority.
func validateCapturedFrame(pair capturedFramePair, frozen obligationBindings, numer, denom uint32) error {
	event, err := decodeEventFields(pair.Event, frozen, numer, denom)
	if err != nil || (event.Kind != 3 && event.Kind != 5 && event.Kind != 7) {
		return errCapturedFrame
	}
	request, err := decodeRequest(pair.Request, frozen)
	if err != nil {
		return errCapturedFrame
	}
	if event.Operation != request.Operation || event.Generation != request.Generation ||
		event.RequestDigest != sha256.Sum256(pair.Request[8:]) ||
		event.CandidateDigest != sha256.Sum256(request.Candidate[:]) {
		return errCapturedFrame
	}
	if event.Kind == 3 {
		if len(pair.Reply) != 0 {
			return errCapturedFrame
		}
		return nil
	}
	outcome, err := validateReply(pair.Reply, pair.Request, frozen)
	if err != nil || event.Outcome != outcome || event.RecordDigest != [32]byte(pair.Reply[66:98]) {
		return errCapturedFrame
	}
	return nil
}

// validateCapturedFrames checks only supplied pairs: at most three per supported
// category and three distinct operation anchors for one attempt. An omitted
// entire pair cannot be detected. No full round trip, lane sequence, causal or
// timing order is required or established, and an empty selection is no evidence.
// In particular, this never applies kind8 or changes writeHistory.
func validateCapturedFrames(pairs []capturedFramePair, frozen obligationBindings, numer, denom uint32) error {
	if _, err := encodeObligationPreimage(frozen); err != nil || numer == 0 || denom == 0 || len(pairs) > 9 {
		return errCapturedFrame
	}
	var events [9]eventEnvelope
	var counts [8]byte
	unique := 0
	for i, pair := range pairs {
		if err := validateCapturedFrame(pair, frozen, numer, denom); err != nil {
			return err
		}
		// The pair validator already verified every event byte and closed kinds.
		event, _ := decodeEventFields(pair.Event, frozen, numer, denom)
		counts[event.Kind]++
		if counts[event.Kind] > 3 {
			return errCapturedFrame
		}
		seen := false
		for j := 0; j < i; j++ {
			if events[j].Operation != event.Operation {
				continue
			}
			seen = true
			if events[j].Kind == event.Kind || !bytes.Equal(pairs[j].Request, pair.Request) {
				return errCapturedFrame
			}
			if event.Kind != 3 && events[j].Kind != 3 && !bytes.Equal(pairs[j].Reply, pair.Reply) {
				return errCapturedFrame
			}
		}
		if !seen {
			unique++
			if unique > 3 {
				return errCapturedFrame
			}
		}
		events[i] = event
	}
	return nil
}

var errReceivedApplied = errors.New("C5B19_RECEIVED_APPLIED")

// receivedAppliedPair selects one well-formed receive/decision correspondence.
// It is not a serialized format or proof that the recorded decision was valid.
// Omitted whole pairs remain undetectable; caller-owned bytes are never retained.
type receivedAppliedPair struct {
	Received capturedFramePair
	Applied  []byte
}

// validateReceivedApplied checks byte correspondence and local ordinal/numeric
// consistency only. Both recorded decisions are representable, but neither a
// valid settle transition nor a rejection's fatal latch is established here.
func validateReceivedApplied(pair receivedAppliedPair, frozen obligationBindings, numer, denom uint32) error {
	if err := validateCapturedFrame(pair.Received, frozen, numer, denom); err != nil {
		return errReceivedApplied
	}
	received, _ := decodeEventFields(pair.Received.Event, frozen, numer, denom)
	applied, err := decodeEventFields(pair.Applied, frozen, numer, denom)
	if err != nil || received.Kind != 7 || applied.Kind != 8 {
		return errReceivedApplied
	}
	if received.Operation != applied.Operation || received.Generation != applied.Generation ||
		received.RequestDigest != applied.RequestDigest || received.CandidateDigest != applied.CandidateDigest ||
		received.Outcome != applied.Outcome || received.RecordDigest != applied.RecordDigest {
		return errReceivedApplied
	}
	if received.Sequence >= applied.Sequence || received.Tick > applied.Tick {
		return errReceivedApplied
	}
	return nil
}

// validateReceivedAppliedPairs checks a supplied control subsequence of at most
// three pairs. Input order is irrelevant; sequence values must be unique and
// ticks nondecreasing in that order. Gaps and zero origins are representable.
// Empty success is no evidence. No history, full trace, timing bound, stop/apply
// causality, durability or lifecycle authority is established or changed.
func validateReceivedAppliedPairs(pairs []receivedAppliedPair, frozen obligationBindings, numer, denom uint32) error {
	if _, err := encodeObligationPreimage(frozen); err != nil || numer == 0 || denom == 0 || len(pairs) > 3 {
		return errReceivedApplied
	}
	var events [6]eventEnvelope
	for i, pair := range pairs {
		if err := validateReceivedApplied(pair, frozen, numer, denom); err != nil {
			return err
		}
		// Pair validation has already verified every byte of both event records.
		received, _ := decodeEventFields(pair.Received.Event, frozen, numer, denom)
		applied, _ := decodeEventFields(pair.Applied, frozen, numer, denom)
		for j := 0; j < i; j++ {
			if events[2*j].Operation == received.Operation {
				return errReceivedApplied
			}
		}
		for k, event := range [2]eventEnvelope{received, applied} {
			for _, prior := range events[:2*i+k] {
				if event.Sequence == prior.Sequence ||
					(event.Sequence < prior.Sequence && event.Tick > prior.Tick) ||
					(event.Sequence > prior.Sequence && event.Tick < prior.Tick) {
					return errReceivedApplied
				}
			}
			events[2*i+k] = event
		}
	}
	return nil
}

var errDecisionHistory = errors.New("C5B19_DECISION_HISTORY")

// decisionHistorySnapshot describes only supplied inert history. Fatal is the
// packet's rejection-derived latch, not full control state or execution authority.
type decisionHistorySnapshot struct {
	History   writeHistorySnapshot
	Fatal     bool
	Decisions uint8
}

// decisionHistory reconciles serial kind3 and whole kind7/8 action groups. A
// begin interleaved between receive and apply is an unsupported selection, not
// proof that its full trace is invalid. No slices, external history, clocks,
// stores or native effects are retained; missing events cannot be detected here.
type decisionHistory struct {
	initialized    bool
	history        writeHistory
	numer, denom   uint32
	fatal          bool
	decisions      uint8
	hasWatermark   bool
	sequence, tick uint64
}

func newDecisionHistory(frozen obligationBindings, numer, denom uint32) (*decisionHistory, error) {
	history, err := newWriteHistory(frozen)
	if err != nil || numer == 0 || denom == 0 {
		return nil, errDecisionHistory
	}
	return &decisionHistory{initialized: true, history: *history, numer: numer, denom: denom}, nil
}

func (h *decisionHistory) snapshot() decisionHistorySnapshot {
	if h == nil {
		return decisionHistorySnapshot{}
	}
	return decisionHistorySnapshot{History: h.history.snapshot(), Fatal: h.fatal, Decisions: h.decisions}
}

// begin records an already supplied history candidate. Even after modeled fatal,
// acceptance supplies no permission to submit, create, start or publish. Actual
// stop/fatal admission needs control state that this bounded oracle does not have.
func (h *decisionHistory) begin(pair capturedFramePair) error {
	if h == nil || !h.initialized {
		return errDecisionHistory
	}
	if err := validateCapturedFrame(pair, h.history.frozen, h.numer, h.denom); err != nil {
		return errDecisionHistory
	}
	event, _ := decodeEventFields(pair.Event, h.history.frozen, h.numer, h.denom)
	if event.Kind != 3 || (h.hasWatermark && (event.Sequence <= h.sequence || event.Tick < h.tick)) {
		return errDecisionHistory
	}
	trial := *h
	if err := trial.history.begin(pair.Request); err != nil {
		return errDecisionHistory
	}
	trial.hasWatermark, trial.sequence, trial.tick = true, event.Sequence, event.Tick
	*h = trial
	return nil
}

// reconcile distinguishes invalid evidence (atomic refusal) from valid evidence
// representing code2 rejection (unchanged history, monotonically latched fatal).
// The individual G3a7 validator permits fresh-ordinal duplicate/stale rejection;
// the separate collection API's no-reused-operation rule does not apply here.
// Strict framing intentionally excludes malformed rejected-frame diagnostics.
func (h *decisionHistory) reconcile(pair receivedAppliedPair) error {
	if h == nil || !h.initialized || h.decisions >= 3 {
		return errDecisionHistory
	}
	if err := validateReceivedApplied(pair, h.history.frozen, h.numer, h.denom); err != nil {
		return errDecisionHistory
	}
	received, _ := decodeEventFields(pair.Received.Event, h.history.frozen, h.numer, h.denom)
	applied, _ := decodeEventFields(pair.Applied, h.history.frozen, h.numer, h.denom)
	if h.hasWatermark && (received.Sequence <= h.sequence || received.Tick < h.tick) {
		return errDecisionHistory
	}
	trial := *h
	expected := byte(2)
	if trial.history.state.Pending && bytes.Equal(pair.Received.Request, trial.history.pendingRequest[:]) {
		if err := trial.history.applyReply(pair.Received.Reply); err == nil {
			expected = 1
		}
	}
	if applied.ApplicationResult != expected {
		return errDecisionHistory
	}
	if expected == 2 {
		trial.fatal = true
	}
	trial.decisions++
	trial.hasWatermark, trial.sequence, trial.tick = true, applied.Sequence, applied.Tick
	*h = trial
	return nil
}

var errSnapshotHistory = errors.New("C5B19_SNAPSHOT_HISTORY")

type snapshotSubmission struct {
	request [397]byte
	reply   [98]byte
	outcome byte
}

// snapshotCorrespondence contains copied represented facts, not a confirmation
// or final-store verdict. AcceptedOutcome zero means no accepted code1 evidence;
// WorkerOutcome zero means no worker evidence was supplied. LaterSubmitted is
// entry order only, never proof of physical supersession or snapshot timing.
type snapshotCorrespondence struct {
	Present         bool
	Operation       wireOperation
	LaterSubmitted  bool
	AcceptedOutcome byte
	WorkerPresent   bool
	WorkerOutcome   byte
	History         decisionHistorySnapshot
}

// snapshotHistory privately retains at most three submitted requests and their
// accepted replies. It cannot load a record into history or import caller state.
// All begin/reconcile semantics remain the existing serial G3a8 contract.
type snapshotHistory struct {
	initialized bool
	history     decisionHistory
	entries     [3]snapshotSubmission
	count       uint8
}

func newSnapshotHistory(frozen obligationBindings, numer, denom uint32) (*snapshotHistory, error) {
	history, err := newDecisionHistory(frozen, numer, denom)
	if err != nil {
		return nil, errSnapshotHistory
	}
	return &snapshotHistory{initialized: true, history: *history}, nil
}

func (h *snapshotHistory) begin(pair capturedFramePair) error {
	if h == nil || !h.initialized || h.count >= 3 {
		return errSnapshotHistory
	}
	trial := *h
	if err := trial.history.begin(pair); err != nil {
		return errSnapshotHistory
	}
	copy(trial.entries[trial.count].request[:], pair.Request)
	trial.count++
	*h = trial
	return nil
}

func (h *snapshotHistory) reconcile(pair receivedAppliedPair) error {
	if h == nil || !h.initialized {
		return errSnapshotHistory
	}
	trial := *h
	if err := trial.history.reconcile(pair); err != nil {
		return errSnapshotHistory
	}
	applied, _ := decodeEventFields(pair.Applied, trial.history.history.frozen, trial.history.numer, trial.history.denom)
	if applied.ApplicationResult == 1 {
		found := false
		for i := uint8(0); i < trial.count; i++ {
			if bytes.Equal(pair.Received.Request, trial.entries[i].request[:]) {
				copy(trial.entries[i].reply[:], pair.Received.Reply)
				trial.entries[i].outcome = applied.Outcome
				found = true
				break
			}
		}
		if !found {
			return errSnapshotHistory
		}
	}
	*h = trial
	return nil
}

// inspect is a nonmutating correspondence query over a supplied observation.
// Explicit absence does not erase accepted history or prove a consistent final
// store. Present bytes can belong to an earlier, pending, failed or indeterminate
// submission. Neither presence nor worker outcome supplies control settlement.
func (h *snapshotHistory) inspect(present bool, record []byte, worker *capturedFramePair) (snapshotCorrespondence, error) {
	if h == nil || !h.initialized {
		return snapshotCorrespondence{}, errSnapshotHistory
	}
	result := snapshotCorrespondence{History: h.history.snapshot()}
	if !present {
		if len(record) != 0 || worker != nil {
			return snapshotCorrespondence{}, errSnapshotHistory
		}
		return result, nil
	}
	frozen := h.history.history.frozen
	operation, err := decodeRecord(record, frozen)
	if err != nil {
		return snapshotCorrespondence{}, errSnapshotHistory
	}
	index := -1
	for i := uint8(0); i < h.count; i++ {
		if validateRecordForRequest(record, h.entries[i].request[:], frozen) == nil {
			index = int(i)
			break
		}
	}
	if index < 0 {
		return snapshotCorrespondence{}, errSnapshotHistory
	}
	entry := h.entries[index]
	digest := sha256.Sum256(record)
	if entry.outcome == 1 && digest != [32]byte(entry.reply[66:98]) {
		return snapshotCorrespondence{}, errSnapshotHistory
	}
	result.Present, result.Operation = true, operation
	result.LaterSubmitted = index+1 < int(h.count)
	result.AcceptedOutcome = entry.outcome
	if worker != nil {
		if err := validateCapturedFrame(*worker, frozen, h.history.numer, h.history.denom); err != nil {
			return snapshotCorrespondence{}, errSnapshotHistory
		}
		event, _ := decodeEventFields(worker.Event, frozen, h.history.numer, h.history.denom)
		if event.Kind != 5 || !bytes.Equal(worker.Request, entry.request[:]) {
			return snapshotCorrespondence{}, errSnapshotHistory
		}
		if event.Outcome == 1 && digest != [32]byte(worker.Reply[66:98]) {
			return snapshotCorrespondence{}, errSnapshotHistory
		}
		if entry.outcome != 0 && !bytes.Equal(worker.Reply, entry.reply[:]) {
			return snapshotCorrespondence{}, errSnapshotHistory
		}
		result.WorkerPresent, result.WorkerOutcome = true, event.Outcome
	}
	return result, nil
}

var errWorkerSidecars = errors.New("C5B19_WORKER_SIDECARS")

// workerSidecarSelection separates independent raw slots from decoding context.
// WorkerReceived is required. Nil WorkerSent means omitted; otherwise it and a
// strict kind5 WorkerReply must both exist. Optional kind7 ControlReceived needs
// that pair. These are supplied in-memory observations, not a sidecar wire format.
type workerSidecarSelection struct {
	WorkerReceived  []byte
	WorkerSent      []byte
	WorkerReply     *capturedFramePair
	ControlReceived *capturedFramePair
}

// Presence/outcomes are represented facts only. In particular accepted control
// evidence does not fill missing worker evidence, and worker evidence never
// supplies an accepted outcome. Values contain no caller or history aliases.
type workerSidecarFacts struct {
	Operation              wireOperation
	ReceivedPresent        bool
	SentPresent            bool
	ControlReceivedPresent bool
	WorkerOutcome          byte
	AcceptedOutcome        byte
}

type workerSidecarCorrespondence struct {
	Entries [3]workerSidecarFacts
	Count   uint8
	History decisionHistorySnapshot
}

// inspectWorkerSidecars checks at most three distinct submitted operations.
// Receive-only and sent-without-control selections are partial evidence; empty
// selection is no evidence. No lane chronology, cross-lane ordering, capture
// completeness/authenticity, syscall success, settlement or authority follows.
// Historical observations never consult or update the current control watermark.
func (h *snapshotHistory) inspectWorkerSidecars(selections []workerSidecarSelection) (workerSidecarCorrespondence, error) {
	if h == nil || !h.initialized || len(selections) > 3 {
		return workerSidecarCorrespondence{}, errWorkerSidecars
	}
	result := workerSidecarCorrespondence{History: h.history.snapshot()}
	frozen := h.history.history.frozen
	for i, selected := range selections {
		operation, err := decodeRequest(selected.WorkerReceived, frozen)
		if err != nil {
			return workerSidecarCorrespondence{}, errWorkerSidecars
		}
		index := -1
		for j := uint8(0); j < h.count; j++ {
			if bytes.Equal(selected.WorkerReceived, h.entries[j].request[:]) {
				index = int(j)
				break
			}
		}
		if index < 0 {
			return workerSidecarCorrespondence{}, errWorkerSidecars
		}
		for j := 0; j < i; j++ {
			if result.Entries[j].Operation.Operation == operation.Operation {
				return workerSidecarCorrespondence{}, errWorkerSidecars
			}
		}
		sent := selected.WorkerSent != nil
		if sent != (selected.WorkerReply != nil) || (!sent && selected.ControlReceived != nil) {
			return workerSidecarCorrespondence{}, errWorkerSidecars
		}
		entry := h.entries[index]
		facts := workerSidecarFacts{Operation: operation, ReceivedPresent: true, AcceptedOutcome: entry.outcome}
		if sent {
			worker := selected.WorkerReply
			if err := validateCapturedFrame(*worker, frozen, h.history.numer, h.history.denom); err != nil {
				return workerSidecarCorrespondence{}, errWorkerSidecars
			}
			event, _ := decodeEventFields(worker.Event, frozen, h.history.numer, h.history.denom)
			if event.Kind != 5 || !bytes.Equal(worker.Request, selected.WorkerReceived) || !bytes.Equal(worker.Reply, selected.WorkerSent) {
				return workerSidecarCorrespondence{}, errWorkerSidecars
			}
			if entry.outcome != 0 && !bytes.Equal(selected.WorkerSent, entry.reply[:]) {
				return workerSidecarCorrespondence{}, errWorkerSidecars
			}
			facts.SentPresent, facts.WorkerOutcome = true, event.Outcome
			if control := selected.ControlReceived; control != nil {
				if err := validateCapturedFrame(*control, frozen, h.history.numer, h.history.denom); err != nil {
					return workerSidecarCorrespondence{}, errWorkerSidecars
				}
				received, _ := decodeEventFields(control.Event, frozen, h.history.numer, h.history.denom)
				if received.Kind != 7 || !bytes.Equal(control.Request, selected.WorkerReceived) || !bytes.Equal(control.Reply, selected.WorkerSent) {
					return workerSidecarCorrespondence{}, errWorkerSidecars
				}
				facts.ControlReceivedPresent = true
			}
		}
		result.Entries[i] = facts
		result.Count++
	}
	return result, nil
}

var errWriteResult = errors.New("C5B19_WRITE_RESULT")

// writeResultPair selects a pre-write captured frame and its required result
// event. It introduces no serialized format. Kind5 Request remains decoding
// context, not independent worker receipt; that evidence belongs to G3a10.
type writeResultPair struct {
	Before capturedFramePair
	Result []byte
}

// ExactFrameCount is only numerical equality to the category's frame length.
// Result/Errno remain raw signed diagnostics, including contradictory values;
// neither validity nor an exact count establishes successful transport or receipt.
type writeResultFacts struct {
	Kind            uint16
	Operation       wireOperation
	Result          int32
	Errno           int32
	ExactFrameCount bool
}

type writeResultCorrespondence struct {
	Entries [6]writeResultFacts
	Count   uint8
}

// inspectWriteResults checks supplied kind3→4 and kind5→6 pairs only. Each local
// pair increases sequence and does not regress ticks. Collection order is free;
// inter-pair lane chronology, sequence uniqueness, cross-lane clock ordering and
// omitted evidence are not checked. No history, retry, settlement or authority is
// created. Returned values never alias input, and every refusal returns all zero.
func inspectWriteResults(pairs []writeResultPair, frozen obligationBindings, numer, denom uint32) (writeResultCorrespondence, error) {
	if _, err := encodeObligationPreimage(frozen); err != nil || numer == 0 || denom == 0 || len(pairs) > 6 {
		return writeResultCorrespondence{}, errWriteResult
	}
	var result writeResultCorrespondence
	var events [6]eventEnvelope
	var counts [6]uint8
	unique := 0
	for i, pair := range pairs {
		if err := validateCapturedFrame(pair.Before, frozen, numer, denom); err != nil {
			return writeResultCorrespondence{}, errWriteResult
		}
		before, _ := decodeEventFields(pair.Before.Event, frozen, numer, denom)
		after, err := decodeEventFields(pair.Result, frozen, numer, denom)
		if err != nil || (before.Kind != 3 && before.Kind != 5) || after.Kind != before.Kind+1 {
			return writeResultCorrespondence{}, errWriteResult
		}
		if before.Operation != after.Operation || before.Generation != after.Generation ||
			before.RequestDigest != after.RequestDigest || before.CandidateDigest != after.CandidateDigest ||
			before.Outcome != after.Outcome || before.RecordDigest != after.RecordDigest {
			return writeResultCorrespondence{}, errWriteResult
		}
		if before.Sequence >= after.Sequence || before.Tick > after.Tick {
			return writeResultCorrespondence{}, errWriteResult
		}
		counts[before.Kind]++
		if counts[before.Kind] > 3 {
			return writeResultCorrespondence{}, errWriteResult
		}
		seen := false
		for j := 0; j < i; j++ {
			if events[j].Operation != before.Operation {
				continue
			}
			seen = true
			if events[j].Kind == before.Kind || !bytes.Equal(pairs[j].Before.Request, pair.Before.Request) {
				return writeResultCorrespondence{}, errWriteResult
			}
		}
		if !seen {
			unique++
			if unique > 3 {
				return writeResultCorrespondence{}, errWriteResult
			}
		}
		operation, _ := decodeRequest(pair.Before.Request, frozen)
		length := int32(397)
		if before.Kind == 5 {
			length = 98
		}
		result.Entries[i] = writeResultFacts{Kind: before.Kind, Operation: operation,
			Result: after.SyscallResult, Errno: after.Errno, ExactFrameCount: after.SyscallResult == length}
		result.Count++
		events[i] = before
	}
	return result, nil
}

var errTransportLanes = errors.New("C5B19_TRANSPORT_LANES")

// validateTransportLanes checks only a partial supplied kind3–8 selection.
// Empty success is no evidence; gaps and arbitrary input order are permitted.
// Within each lane sequences are unique and ticks nondecreasing in sequence
// order. Different lanes have independent sequences and clocks. This does not
// check frames, tuple correspondence, pair presence/order or decision history;
// those remain separate obligations. No full trace, effects or authority follow.
// Input slices/bytes are never reordered, changed or retained.
func validateTransportLanes(rawEvents [][]byte, frozen obligationBindings, numer, denom uint32) error {
	if _, err := encodeObligationPreimage(frozen); err != nil || numer == 0 || denom == 0 || len(rawEvents) > 18 {
		return errTransportLanes
	}
	var events [18]eventEnvelope
	var counts [9]uint8
	unique := 0
	for i, raw := range rawEvents {
		event, err := decodeEventFields(raw, frozen, numer, denom)
		if err != nil || event.Kind < 3 || event.Kind > 8 {
			return errTransportLanes
		}
		counts[event.Kind]++
		if counts[event.Kind] > 3 {
			return errTransportLanes
		}
		seen := false
		for _, prior := range events[:i] {
			if prior.Operation == event.Operation {
				seen = true
				if prior.Kind == event.Kind {
					return errTransportLanes
				}
			}
			if prior.Lane != event.Lane {
				continue
			}
			if event.Sequence == prior.Sequence ||
				(event.Sequence < prior.Sequence && event.Tick > prior.Tick) ||
				(event.Sequence > prior.Sequence && event.Tick < prior.Tick) {
				return errTransportLanes
			}
		}
		if !seen {
			unique++
			if unique > 3 {
				return errTransportLanes
			}
		}
		events[i] = event
	}
	return nil
}

// D1 synthetic v1 adapter. A verdict describes a closed evidence pattern,
// never an execution permission, public result or release of capacity.
type attemptVerdict byte

const (
	invalidAttempt attemptVerdict = iota
	preparationRefused
	absenceRecorded
	storagePending
	storageUncertain
	timingViolation
	custodyFailure
	naturalAbsence
	signalUncertain
	storagePendingLate
)

// Frozen by the synthetic case, never inferred from an untrusted trace.
type storeFault struct {
	Kind, Site byte
	DelayMS    uint64
}

func (f storeFault) valid() bool {
	if f == (storeFault{}) {
		return true
	}
	return (f.Kind == 2 || f.Kind == 3) && f.Site >= 1 && f.Site <= 4 && (f.DelayMS == 0 || f.DelayMS == 800 || f.DelayMS == 1200 || f.DelayMS == 1600)
}

type attemptContext struct {
	ExclusiveWaiter, DefaultDisposition bool
	Blocked                             bool // modeled indefinite stall at A/B/C, never a live fault

	Fault               storeFault
	Bindings            obligationBindings
	Fixture, Supervisor [32]byte
	Numer, Denom        uint32
}
type attemptFrames struct{ Request, WorkerReceived, WorkerSent, Received []byte }
type attemptCapture struct {
	ClaimedSuccess                     bool // explicitly ignored
	PublicCompletion, CapacityReleased bool
	Cancel                             []byte
	Lanes                              [3][]byte
	Frames                             []attemptFrames
	Fixture, Supervisor                [32]byte
	Record                             []byte
}

var errAttempt = errors.New("C5B19_INCOMPLETE_ATTEMPT")

// Each cursor owns one sequence domain. A failed read poisons the cursor,
// including when a missing event would otherwise look like a zero return.
type evidenceLane struct {
	raw  []byte
	ctx  attemptContext
	last uint64
	bad  bool
}

func (l *evidenceLane) take(k uint16) (eventEnvelope, []byte) {
	if l.bad || len(l.raw) < 256 {
		l.bad = true
		return eventEnvelope{}, nil
	}
	raw := l.raw[:256]
	l.raw = l.raw[256:]
	e, err := decodeEventFields(raw, l.ctx.Bindings, l.ctx.Numer, l.ctx.Denom)
	if err != nil || e.Kind != k || e.Tick < l.last {
		l.bad = true
		return eventEnvelope{}, nil
	}
	l.last = e.Tick
	return e, raw
}
func (l *evidenceLane) done() bool { return !l.bad && len(l.raw) == 0 }

// Compare unsigned 128-bit products without rounding or adding to ticks.
func (c attemptContext) elapsed(start, end, ns uint64) int {
	if end < start {
		return 1
	}
	hi, lo := bits.Mul64(end-start, uint64(c.Numer))
	bound := ns * uint64(c.Denom) // ns <= 1.2e9 and denominator is uint32
	if hi != 0 || lo > bound {
		return 1
	}
	if lo == bound {
		return 0
	}
	return -1
}

type attemptReader struct {
	ctx                                  attemptContext
	control, worker                      evidenceLane
	history                              *snapshotHistory
	frames                               []attemptFrames
	pending                              *attemptFrames
	record                               []byte
	faultSeen, uncertain                 bool
	lastApply, requestTick, prewriteTick uint64
}

// begin and settle are separate transitions. The worker can describe a
// publication, but only the control lane can remove the single pending slot.
func (r *attemptReader) begin(kind byte, id [32]byte, disposition byte) bool {
	if len(r.frames) == 0 || r.pending != nil {
		return false
	}
	f := &r.frames[0]
	r.frames = r.frames[1:]
	c := r.ctx
	op, err := decodeRequest(f.Request, c.Bindings)
	if err != nil || op.Kind != kind || !bytes.Equal(f.Request, f.WorkerReceived) {
		return false
	}
	if kind == 2 && [32]byte(op.Candidate[2:34]) != id {
		return false
	}
	if kind == 3 && ([32]byte(op.Candidate[34:66]) != id || op.Candidate[67] != disposition) {
		return false
	}
	req, before := r.control.take(3)
	sent, after := r.control.take(4)
	if r.control.bad || sent.SyscallResult != 397 || sent.Errno != 0 {
		return false
	}
	start := capturedFramePair{Event: before, Request: f.Request}
	if r.history.begin(start) != nil {
		return false
	}
	r.pending = f
	r.requestTick = req.Tick
	writes := []writeResultPair{{start, after}}
	same := func(e eventEnvelope) bool {
		return e.Operation == req.Operation && e.Generation == req.Generation && e.RequestDigest == req.RequestDigest && e.CandidateDigest == req.CandidateDigest
	}
	var edge eventEnvelope
	if c.Fault.Kind == kind {
		edge, _ = r.worker.take(26)
		if edge.Tick < req.Tick || !same(edge) || edge.Flags != uint32(c.Fault.Site) {
			return false
		}
		r.faultSeen = true
		if c.Blocked {
			if f.WorkerSent != nil || f.Received != nil {
				return false
			}
			if edge.Flags >= 2 {
				r.record = f.Request
			}
			if _, err := inspectWriteResults(writes, c.Bindings, c.Numer, c.Denom); err != nil {
				return false
			}
			_, err = r.history.inspectWorkerSidecars([]workerSidecarSelection{{WorkerReceived: f.WorkerReceived}})
			return err == nil
		}
	}
	stored, _ := r.worker.take(27)
	if stored.Tick < req.Tick || !same(stored) || r.worker.bad {
		return false
	}
	if c.Fault.Kind == kind && c.elapsed(edge.Tick, stored.Tick, c.Fault.DelayMS*1_000_000) < 0 {
		return false
	}
	// Only the predeclared B-site uncertainty has a visible renamed but
	// unconfirmed candidate in this finite corpus.
	if edge.Flags >= 3 && stored.Outcome != 1 || edge.Flags == 2 && stored.Outcome == 2 {
		return false
	}
	if stored.Outcome == 1 || stored.Outcome == 3 && edge.Flags == 2 {
		r.record = f.Request
	}
	selection := workerSidecarSelection{WorkerReceived: f.WorkerReceived}
	if edge.Flags == 4 {
		if stored.Outcome != 1 || f.WorkerSent != nil || f.Received != nil {
			return false
		}
	} else {
		reply, worker := r.worker.take(5)
		r.prewriteTick = reply.Tick
		written, result := r.worker.take(6)
		if r.worker.bad || reply.Outcome != stored.Outcome || written.SyscallResult != 98 || written.Errno != 0 {
			return false
		}
		publication := capturedFramePair{worker, f.WorkerReceived, f.WorkerSent}
		selection.WorkerSent = f.WorkerSent
		selection.WorkerReply = &publication
		writes = append(writes, writeResultPair{publication, result})
	}
	if _, err := inspectWriteResults(writes, c.Bindings, c.Numer, c.Denom); err != nil {
		return false
	}
	_, err = r.history.inspectWorkerSidecars([]workerSidecarSelection{selection})
	return err == nil
}

func (r *attemptReader) settle() byte {
	f := r.pending
	if f == nil || len(f.Received) != 98 || !bytes.Equal(f.Received, f.WorkerSent) {
		return 0
	}
	arrival, received := r.control.take(7)
	// Only a matched send constrains its receive. Ties are valid.
	if arrival.Tick < r.prewriteTick {
		return 0
	}
	// This is a control-to-control bound. Worker timestamps never drive this lane.
	if r.ctx.Fault.Kind == f.Request[304] && r.ctx.elapsed(r.requestTick, arrival.Tick, r.ctx.Fault.DelayMS*1_000_000) < 0 {
		return 0
	}
	applied, decision := r.control.take(8)
	receipt := capturedFramePair{received, f.Request, f.Received}
	if r.control.bad || applied.ApplicationResult != 1 || r.history.reconcile(receivedAppliedPair{receipt, decision}) != nil {
		return 0
	}
	r.pending = nil
	r.lastApply = applied.Tick
	if applied.Outcome != 1 {
		r.uncertain = true
	}
	return applied.Outcome
}

func (r *attemptReader) finish(a attemptCapture, v attemptVerdict) (attemptVerdict, error) {
	if v == invalidAttempt || !r.control.done() || !r.worker.done() || len(r.frames) != 0 || r.faultSeen != (r.ctx.Fault.Kind != 0) {
		return invalidAttempt, errAttempt
	}
	if (r.pending != nil) != (v == storagePending || v == storagePendingLate) || r.pending != nil && r.pending.Received != nil {
		return invalidAttempt, errAttempt
	}
	if r.record == nil {
		if len(a.Record) != 0 {
			return invalidAttempt, errAttempt
		}
	} else if validateRecordForRequest(a.Record, r.record, r.ctx.Bindings) != nil {
		return invalidAttempt, errAttempt
	}
	if _, err := r.history.inspect(r.record != nil, a.Record, nil); err != nil {
		return invalidAttempt, errAttempt
	}
	return v, nil
}

func checkAttempt(c attemptContext, a attemptCapture) (attemptVerdict, error) {
	if !c.ExclusiveWaiter || !c.DefaultDisposition || !c.Fault.valid() {
		return invalidAttempt, errAttempt
	}
	if c.Blocked && (c.Fault.Kind == 0 || c.Fault.Site == 4 || c.Fault.DelayMS != 0) {
		return invalidAttempt, errAttempt
	}
	if a.PublicCompletion || a.CapacityReleased || len(a.Cancel) > 57 {
		return invalidAttempt, errAttempt
	}
	if c.Fixture == [32]byte{} || c.Supervisor == [32]byte{} || c.Fixture != a.Fixture || c.Supervisor != a.Supervisor ||
		len(a.Frames) > 3 || len(a.Record) > 395 {
		return invalidAttempt, errAttempt
	}
	if !controlBudget(a.Lanes[0]) {
		return invalidAttempt, errAttempt
	}
	var lanes [3]evidenceLane
	for i, raw := range a.Lanes {
		if err := validateLaneEnvelope(raw, byte(i+1), 1, c.Bindings, c.Numer, c.Denom); err != nil {
			return invalidAttempt, err
		}
		lanes[i] = evidenceLane{ctx: c, raw: raw}
	}
	lanes[2].take(29)
	if !lanes[2].done() {
		return invalidAttempt, errAttempt
	}
	history, err := newSnapshotHistory(c.Bindings, c.Numer, c.Denom)
	if err != nil {
		return invalidAttempt, err
	}
	r := attemptReader{ctx: c, control: lanes[0], worker: lanes[1], history: history, frames: a.Frames}
	return r.finish(a, r.replay(a.Cancel))
}

const secondNS = 1_000_000_000

func (r *attemptReader) cancelled(frame []byte) bool {
	b := r.ctx.Bindings
	return validateCancellationFrame(frame, cancelBindings{b.Attempt, b.Approval, b.Registration}) == nil
}

func (r *attemptReader) replay(cancel []byte) attemptVerdict {
	c := r.ctx
	take := func(k uint16) eventEnvelope { e, _ := r.control.take(k); return e }
	endpoint := take(1).Tick
	if endpoint == 0 || !r.begin(1, [32]byte{}, 0) {
		return invalidAttempt
	}
	// Expiry or cancellation while preparation is outstanding closes creation
	// even if a late confirmation follows.
	if r.control.next() == 2 || r.control.next() == 12 {
		if r.control.next() == 2 {
			e := take(2)
			if len(cancel) != 0 || e.AuxiliaryTick != endpoint || c.elapsed(endpoint, e.Tick, secondNS) < 0 {
				return invalidAttempt
			}
		} else {
			if !r.cancelled(cancel) {
				return invalidAttempt
			}
			cancelAt := take(12)
			if take(19).AuxiliaryTick != cancelAt.Tick {
				return invalidAttempt
			}
		}
		if r.control.next() == 0 {
			return storagePending
		}
		if r.settle() == 0 {
			return invalidAttempt
		}
		return preparationRefused
	}
	out := r.settle()
	if out == 0 {
		return invalidAttempt
	}
	if out != 1 {
		if len(cancel) != 0 {
			return invalidAttempt
		}
		if out == 3 {
			return storageUncertain
		}
		return preparationRefused
	}
	if r.control.next() == 12 {
		if !r.cancelled(cancel) {
			return invalidAttempt
		}
		e := take(12)
		if e.Tick <= r.lastApply || take(19).AuxiliaryTick != e.Tick {
			return invalidAttempt
		}
		return preparationRefused
	}
	check := take(2)
	if check.AuxiliaryTick != endpoint {
		return invalidAttempt
	}
	if c.elapsed(endpoint, check.Tick, secondNS) >= 0 && len(cancel) == 0 {
		return preparationRefused
	}
	spawn := take(9)
	created := take(10)
	frozen := take(11)
	id, err := deriveProcessIdentity(c.Bindings.Attempt, created.PID, created.Sequence, created.Tick, c.Fixture)
	if err != nil || created.Errno != 0 || created.SyscallResult != int32(created.PID) || frozen.PID != created.PID || frozen.ProcessIdentity != id || c.elapsed(endpoint, spawn.Tick, secondNS) >= 0 {
		return invalidAttempt
	}
	if c.elapsed(endpoint, created.Tick, secondNS) >= 0 {
		if len(cancel) != 0 {
			return invalidAttempt
		}
		fatal := take(18)
		if take(19).AuxiliaryTick != fatal.Tick {
			return invalidAttempt
		}
		return r.cleanup(created.PID, id, fatal.Tick, true)
	}
	if !r.begin(2, id, 0) {
		return invalidAttempt
	}
	if r.control.next() == 7 {
		if r.settle() == 0 || c.elapsed(endpoint, r.lastApply, secondNS) >= 0 {
			return invalidAttempt
		}
	}
	action, late := r.trigger(endpoint, cancel)
	if action == 0 {
		return invalidAttempt
	}
	stop := take(19)
	if stop.AuxiliaryTick != action {
		return invalidAttempt
	}
	// A ready same-tick reply may settle only after the stop latch. A later
	// reply can also arrive after observed absence, never as a prerequisite.
	if r.pending != nil && r.control.next() == 7 {
		if r.settle() == 0 || r.lastApply != stop.Tick {
			return invalidAttempt
		}
	}
	return r.cleanup(created.PID, id, action, late)
}

func (r *attemptReader) trigger(endpoint uint64, cancel []byte) (uint64, bool) {
	c := r.ctx
	take := func(k uint16) eventEnvelope { e, _ := r.control.take(k); return e }
	var start uint64
	if r.control.next() == 2 {
		if r.pending != nil || r.uncertain {
			return 0, false
		}
		check := take(2)
		if check.AuxiliaryTick != endpoint {
			return 0, false
		}
		if r.control.next() != 18 {
			start = take(13).Tick
			take(14)
			sent := take(15)
			post := take(16)
			if sent.SyscallResult != 1 || sent.Errno != 0 || post.AuxiliaryTick != start || c.elapsed(endpoint, start, secondNS) >= 0 {
				return 0, false
			}
			if c.elapsed(endpoint, post.Tick, secondNS) >= 0 {
				if len(cancel) != 0 {
					return 0, false
				}
				return take(18).Tick, true
			}
		}
	}
	switch r.control.next() {
	case 12:
		if !r.cancelled(cancel) {
			return 0, false
		}
		e := take(12)
		anchor := start
		if start == 0 {
			anchor = endpoint
		}
		// For the finite corpus, stop wins a tie at final admission even
		// when identity settled on a previous tick. A later lane index
		// alone cannot resolve that race in favor of starting.
		if start != 0 && e.Tick <= start {
			return 0, false
		}
		if r.pending == nil && e.Tick <= r.lastApply {
			return 0, false
		}
		if c.elapsed(anchor, e.Tick, secondNS) >= 0 {
			return 0, false
		}
		return e.Tick, false
	case 18:
		fatal := take(18)
		if len(cancel) != 0 || start != 0 || (!r.uncertain && c.elapsed(endpoint, fatal.Tick, secondNS) < 0) {
			return 0, false
		}
		return fatal.Tick, c.elapsed(endpoint, fatal.Tick, secondNS) > 0
	case 17:
		wall := take(17)
		if len(cancel) != 0 || start == 0 || c.elapsed(start, wall.AuxiliaryTick, secondNS) != 0 || wall.Tick < wall.AuxiliaryTick {
			return 0, false
		}
		return wall.AuxiliaryTick, wall.Tick != wall.AuxiliaryTick
	}
	return 0, false
}

func (r *attemptReader) cleanup(pid uint32, id [32]byte, action uint64, late bool) attemptVerdict {
	c := r.ctx
	take := func(k uint16) eventEnvelope { e, _ := r.control.take(k); return e }
	owns := func(e eventEnvelope) bool { return e.PID == pid && e.ProcessIdentity == id }
	// A zero-return wait for the exact child is the only supported live
	// observation. Terminal or failed waits can never license the latch.
	probe := take(23)
	live := take(24)
	if !owns(probe) || !owns(live) {
		return invalidAttempt
	}
	if live.SyscallResult == -1 && live.Errno == 10 {
		return custodyFailure
	}
	if live.SyscallResult == int32(pid) && live.Errno == 0 && live.WaitStatus == 0 {
		absence := take(25)
		if !owns(absence) || absence.Tick != live.Tick {
			return invalidAttempt
		}
		return r.terminal(id, late || c.elapsed(action, absence.Tick, 1_200_000_000) > 0, naturalAbsence)
	}
	if live.SyscallResult != 0 || live.Errno != 0 || live.WaitStatus != 0 {
		return invalidAttempt
	}
	latch := take(20)
	call := take(21)
	result := take(22)
	if !owns(latch) || !owns(call) || !owns(result) {
		return invalidAttempt
	}
	verdict := absenceRecorded
	expected := uint32(9)
	switch {
	case result.SyscallResult == 0 && result.Errno == 0:
	case result.SyscallResult == -1 && result.Errno == 3:
		verdict = custodyFailure
		expected = 0
	case result.SyscallResult == -1 && result.Errno == 4:
		verdict = signalUncertain
	default:
		return invalidAttempt
	}
	var status eventEnvelope
	previous := live.Tick
	for pairs := 2; ; pairs++ {
		wait := take(23)
		status = take(24)
		if !withinControlBudget(pairs, 0) || !owns(wait) || !owns(status) || status.Errno != 0 || c.elapsed(previous, wait.Tick, 1_000_000) < 0 {
			return invalidAttempt
		}
		if status.SyscallResult != 0 {
			break
		}
		previous = status.Tick
	}
	absence := take(25)
	if !owns(absence) || status.SyscallResult != int32(pid) || status.Errno != 0 || status.WaitStatus != expected || absence.Tick != status.Tick {
		return invalidAttempt
	}
	return r.terminal(id, late || c.elapsed(latch.Tick, absence.Tick, secondNS) > 0 || c.elapsed(action, absence.Tick, 1_200_000_000) > 0, verdict)
}

func (r *attemptReader) terminal(id [32]byte, late bool, verdict attemptVerdict) attemptVerdict {
	c := r.ctx
	pendingVerdict := storagePending
	disposition := byte(1)
	if late {
		pendingVerdict = storagePendingLate
		disposition = 2
	}
	if r.pending != nil {
		if r.control.next() == 0 && (c.Fault.Site == 4 || c.Blocked) {
			return pendingVerdict
		}
		if r.settle() == 0 {
			return invalidAttempt
		}
	}
	if !r.begin(3, id, disposition) {
		return invalidAttempt
	}
	if c.Fault.Kind == 3 && (c.Fault.Site == 4 || c.Blocked) {
		return pendingVerdict
	}
	if r.settle() == 0 {
		return invalidAttempt
	}
	if disposition == 2 {
		return timingViolation
	}
	if r.uncertain {
		return storageUncertain
	}
	return verdict
}

func (l *evidenceLane) next() uint16 {
	if l.bad || len(l.raw) < 256 {
		return 0
	}
	return binary.BigEndian.Uint16(l.raw[6:8])
}

func withinControlBudget(pairs, other int) bool {
	return pairs >= 0 && pairs <= 6999 && other >= 0 && other <= 512 && 2*pairs+other <= 32768
}

func controlBudget(lane []byte) bool {
	if len(lane) == 0 || len(lane)%256 != 0 {
		return false
	}
	if len(lane) > 32768*256 {
		return false
	}
	calls, results, other := 0, 0, 0
	for raw := lane; len(raw) >= 256; raw = raw[256:] {
		switch binary.BigEndian.Uint16(raw[6:8]) {
		case 23:
			calls++
		case 24:
			results++
		default:
			other++
		}
	}
	if calls != results || !withinControlBudget(calls, other) {
		return false
	}
	return true
}

// v2 offline consumer. The trust record is provisioned separately from either pipe.
type trust struct {
	release            [32]byte
	station, service   *ecdsa.PublicKey
	tuple              [386]byte
	harness, custodian [80]byte
	a, b, nonce        [32]byte
}
type entry struct {
	object                             [16]byte
	slot                               int
	readonly, regular, private, single bool
	data                               []byte
}
type snapshot [11]entry

var lengths = [11]int{8390158, 263694, 256, 77, 24, 64, 81, 48, 395, 32, 0}

func sum(x []byte) []byte { h := sha256.Sum256(x); return h[:] }
func signed(k *ecdsa.PublicKey, kind byte, m []byte, n int) bool {
	if len(m) != n+65 || m[0] != kind || k == nil || k.Curve != elliptic.P256() {
		return false
	}
	r := new(big.Int).SetBytes(m[n+1 : n+33])
	s := new(big.Int).SetBytes(m[n+33:])
	if s.Cmp(new(big.Int).Rsh(new(big.Int).Set(k.Params().N), 1)) > 0 {
		return false
	}
	return ecdsa.Verify(k, sum(append([]byte("C5B19/v2/"), m[:n+1]...)), r, s)
}
func unpack(raw []byte, sizes ...int) ([][]byte, bool) {
	if len(raw) > 8192 {
		return nil, false
	}
	var frames [][]byte
	for _, size := range sizes {
		if len(raw) < 2 {
			return nil, false
		}
		n := int(binary.BigEndian.Uint16(raw))
		raw = raw[2:]
		if n > len(raw) || (size != 0 && n != size) {
			return nil, false
		}
		frames = append(frames, raw[:n:n])
		raw = raw[n:]
	}
	return frames, len(raw) == 0
}
func (p *trust) common(x [][]byte) bool {
	r, q, d := x[0], x[1], x[2]
	if p.station == nil || p.service == nil {
		return false
	}
	station, err := p.station.Bytes()
	if err != nil {
		return false
	}
	service, err := p.service.Bytes()
	if err != nil {
		return false
	}
	return bytes.Equal(r[93:158], station) && bytes.Equal(r[158:223], service) &&
		bytes.Equal(r[415:447], p.harness[48:]) && bytes.Equal(r[543:575], p.custodian[48:]) &&
		string(r[:4]) == "C5R2" && bytes.Equal(sum(r), p.release[:]) &&
		bytes.Equal(p.tuple[:32], p.release[:]) && signed(p.service, 4, q, 642) &&
		signed(p.station, 5, d, 33) && d[33] == 1 && bytes.Equal(d[1:33], sum(q)) &&
		bytes.Equal(q[1:387], p.tuple[:]) && bytes.Equal(q[387:467], p.harness[:]) &&
		bytes.Equal(q[467:547], p.custodian[:]) && bytes.Equal(q[547:579], p.a[:]) &&
		bytes.Equal(q[579:611], p.b[:]) && bytes.Equal(q[611:643], sum(p.nonce[:]))
}
func (p *trust) bootstrap(raw []byte) bool {
	x, ok := unpack(raw, 767, 707, 98, 0)
	if !ok || !p.common(x) {
		return false
	}
	m := x[3]
	return len(m) >= 164 && len(m) <= 4259 && int(binary.BigEndian.Uint16(m[161:])) == len(m)-163 &&
		signed(p.service, 6, m[:161], 96) && bytes.Equal(m[1:33], sum(x[1])) &&
		bytes.Equal(m[33:65], sum(x[2])) && bytes.Equal(m[65:97], sum(m[163:]))
}
func (p *trust) authenticate(raw []byte, files snapshot, now uint64) bool {
	x, ok := unpack(raw, 767, 707, 98, 106, 805)
	if !ok || !p.common(x) {
		return false
	}
	a, m := x[3], x[4]
	if a[0] != 7 || a[105] != 15 || !bytes.Equal(a[65:97], p.nonce[:]) ||
		!signed(p.service, 8, m, 740) || m[113] != 1 ||
		!bytes.Equal(a[1:33], sum(x[1])) || !bytes.Equal(a[33:65], sum(x[2])) ||
		!bytes.Equal(m[1:65], a[1:65]) || !bytes.Equal(m[65:97], sum(a)) ||
		!bytes.Equal(m[97:113], p.tuple[194:210]) {
		return false
	}
	seen := map[[16]byte]bool{}
	for i, f := range files {
		e := m[114+i*57:][:57]
		if f.slot != i+3 || !f.readonly || !f.regular || !f.single || !f.private ||
			f.object == [16]byte{} || seen[f.object] || len(f.data) != lengths[i] ||
			e[0] != byte(i) || !bytes.Equal(e[1:17], f.object[:]) ||
			binary.BigEndian.Uint64(e[17:25]) != uint64(len(f.data)) || !bytes.Equal(e[25:], sum(f.data)) {
			return false
		}
		if i < 8 && !bytes.Equal(f.object[:], p.tuple[258+16*i:274+16*i]) {
			return false
		}
		seen[f.object] = true
	}
	u := binary.BigEndian
	t0 := u.Uint64(a[97:105])
	h, inv, origin, custody := files[2].data, files[3].data, files[4].data, files[5].data
	n, d := u.Uint32(h[32:]), u.Uint32(h[36:])
	hi, lo := bits.Mul64(now-t0, uint64(n))
	return n != 0 && d != 0 && now >= t0 && t0 >= u.Uint64(h[16:]) && t0 != 0 &&
		hi == 0 && lo < 9000000000*uint64(d) &&
		bytes.Equal(files[10].object[:], p.tuple[242:258]) &&
		bytes.Equal(files[9].data, sum(files[8].data)) &&
		bytes.Equal(inv[:32], sum(x[1])) && bytes.Equal(inv[32:48], m[97:113]) &&
		bytes.Equal(origin[:16], inv[32:48]) && bytes.Equal(inv[48:64], p.tuple[80:96]) &&
		bytes.Equal(inv[64:76], custody[:12]) && inv[76] == 1
}
