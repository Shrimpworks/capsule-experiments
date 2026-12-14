// Passive effects only. No OS tokens, Mach rights, child or signing authority.
#pragma once
#include <stdbool.h>
#include <stdint.h>
#include <stddef.h>
enum step {
    HELLO, ENDPOINT, BIND, REQUEST, SPEND, TRANSFER, RECEIVED, DRAINED,
    SUPERVISOR, LOCK, REVOKE, FIXTURE, STOP, REAP, FINALIZE, REDEEM, SNAPSHOT,
    REPLACE, VERIFY, DONE
};
enum proof {
    IDENTITY, LAUNCH, CONFIG, POLICY, GRANT, SEAT, CLOCK, SINGLE, PEER, PHASE,
    PAPER, SIGNATURE, SYNCED, RIGHTS, ORIGINALS_CLOSED, CALLBACK_RETURNED,
    VALIDATED, BARRIER, RELEASED, QUIET, LIMITS, SLOT, SCOPE, LOCKED,
    ACCESS_ENDED, NO_INHERIT, EXCLUSIVE, EXACT_STATUS, EOF_SEEN, FINAL_FILES,
    NO_WRITERS, ANCHOR, RENAME, IMMUTABLE, REPLACEMENT, ORACLE, PROOFS
};
#define BIT(x) (UINT64_C(1) << (x))
typedef struct {
    uint64_t tick,birth,sequence;
    unsigned pid, status, error;
    int waited;
    bool fixture_absent, exclusive, default_chld;
} WaitSample;
typedef struct {
    unsigned pid;
    uint64_t birth,sequence;
    bool custody_lost, presented, durable, cleanup_attempted;
    enum step next;
    bool uncertain_scope,failed, activated, issued, scoped, locked, supervisor, child, stopped, reaped, redeemed;
    unsigned attempted, uncertain; uint64_t spawn; bool watchdog;
    uint64_t t0, last;
} Session;
typedef struct { bool spent; uint8_t request[32]; } Register;
typedef struct {
    uint64_t proofs, now;
    unsigned close_failures;
    WaitSample wait;
    bool lost;
} Observation;
bool advance(Session *, Register *, const uint8_t[32], enum step, Observation);
uint64_t required(enum step);
bool consume(Register *,const uint8_t[32],bool);
bool scope_change(Session *,enum step);
bool ceremony(const char *,size_t,uint8_t *,size_t);
bool bounds(unsigned,unsigned,unsigned,unsigned,unsigned);
bool clock_pair(uint64_t,uint64_t,uint64_t,uint64_t,uint64_t,uint64_t);
bool service_step(Session *,enum step);
bool needs_original(enum step);

// Simulated capabilities. No descriptor numbers are operated on.
typedef struct {
    unsigned writers, queued, received;
    bool callback_done, barrier, copies_gone, ack, latched;
} Transfer;
enum delivery { COPY, ENQUEUE, DROP_LOCAL, RETURN_CALLBACK, SEND_BARRIER, RECEIPT, ACK };
bool deliver(Transfer *,enum delivery);
bool finish_custody(Session *,WaitSample);
bool persist(Session *,bool,bool,bool);
bool balance(Session *,bool);
bool worker_scope(Session *,bool,bool);

bool within(uint64_t,uint64_t,uint32_t,uint32_t);
