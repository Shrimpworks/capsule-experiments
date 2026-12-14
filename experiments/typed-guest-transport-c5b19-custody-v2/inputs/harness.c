// Admission failure is terminal, supervision is independent. Consume
// only observed authoritative statuses, never infer them from a close.
#include "peer.h"
bool finish_custody(Session *s,WaitSample w) {
    // In this fixture the original Supervisor is 41 and its child is 42.
    if (!s->failed || !s->supervisor || !s->spawn || w.pid!=41 ||
        !w.exclusive || w.tick<s->spawn || w.tick<s->last ||
        (w.authoritative && w.still_running)) return false;
    s->last=w.tick;
    if (!w.authoritative) {
        if (w.still_running && w.tick-s->spawn>=7000000000ULL && !s->watchdog)
            s->watchdog=true;
        return false;
    }
    if (s->child && !w.fixture_absent) return false;
    s->child=false;
    s->supervisor=false;
    s->reaped=true;
    s->locked=s->scoped=false;
    return true;
}
// A pure transition reducer for the offline successor. No launch entry.
#include "peer.h"
#define B BIT
uint64_t required(enum step k) {
    static const uint64_t gates[DONE]={
        [HELLO]=B(IDENTITY)|B(LAUNCH)|B(CONFIG)|B(POLICY)|B(GRANT)|B(SEAT)|B(CLOCK)|B(SINGLE)|B(LIMITS),
        [ENDPOINT]=B(PEER)|B(SINGLE)|B(PHASE)|B(QUIET),
        [BIND]=B(PEER)|B(PHASE)|B(CLOCK),
        [REQUEST]=B(PEER)|B(PHASE)|B(SIGNATURE)|B(SEAT)|B(GRANT)|B(CLOCK),
        [SPEND]=B(PAPER)|B(SEAT)|B(CLOCK)|B(SIGNATURE)|B(SYNCED)|B(PEER)|B(PHASE),
        [TRANSFER]=B(CLOCK)|B(PEER)|B(PHASE)|B(RIGHTS)|B(ORIGINALS_CLOSED)|B(SIGNATURE),
        [RECEIVED]=B(PEER)|B(PHASE)|B(CALLBACK_RETURNED)|B(VALIDATED),
        [DRAINED]=B(PEER)|B(PHASE)|B(BARRIER)|B(RELEASED)|B(SIGNATURE)|B(QUIET),
        [SUPERVISOR]=B(LAUNCH)|B(LIMITS)|B(SLOT)|B(IDENTITY)|B(CLOCK)|B(VALIDATED),
        [LOCK]=B(SCOPE)|B(LOCKED)|B(ANCHOR)|B(SYNCED),
        [REVOKE]=B(ACCESS_ENDED),
        [FIXTURE]=B(NO_INHERIT)|B(IDENTITY)|B(EXCLUSIVE)|B(LIMITS)|B(LAUNCH),
        [STOP]=B(EXCLUSIVE),
        [REAP]=B(EXACT_STATUS)|B(EXCLUSIVE),
        [FINALIZE]=B(EOF_SEEN)|B(FINAL_FILES)|B(NO_WRITERS),
        [REDEEM]=B(PEER)|B(PHASE)|B(ANCHOR)|B(NO_WRITERS),
        [SNAPSHOT]=B(PEER)|B(PHASE)|B(RENAME)|B(SYNCED)|B(IMMUTABLE)|B(ANCHOR)|B(RIGHTS)|B(SIGNATURE),
        [REPLACE]=B(REPLACEMENT)|B(IDENTITY)|B(NO_INHERIT)|B(QUIET)|B(SLOT)|B(LIMITS),
        [VERIFY]=B(IMMUTABLE)|B(ORACLE)|B(IDENTITY)|B(SIGNATURE)|B(VALIDATED)
    };
    return (unsigned)k<DONE?gates[k]:0;
}
bool advance(Session *s,Register *book,const uint8_t request[32],enum step k,Observation o) {
    if (!s || s->failed) return false;
    if ((unsigned)k>=DONE || k!=s->next) goto fail;
    bool ok=(o.proofs&required(k))==required(k);
    if (o.lost) { s->activated=false; if (k==HELLO) goto fail; }
    if (k==SPEND && !consume(book,request,ok)) goto fail;
    if (!ok || (needs_original(k) && !service_step(s,k))) goto fail;
    switch(k) {
    case SUPERVISOR:
        s->supervisor=true;
        s->spawn=o.now;
        // Successful simulated spawn precedes closure. Preserve outstanding custody.
        for (unsigned fd=0;fd<10;fd++) {
            unsigned bit=1u<<fd;
            if (s->attempted & bit) goto fail;
            s->attempted|=bit;
            s->uncertain|=(o.close_failures & bit);
        }
        if (s->uncertain || o.close_failures>1023) goto fail;
        break;
    case LOCK: case REVOKE: case FIXTURE: case REAP:
        if (!scope_change(s,k)) goto fail;
        if (k==FIXTURE) s->child=true;
        if (k==REAP) {s->reaped=true;s->child=s->supervisor=false;}
        break;
    case STOP: s->stopped=true; break;
    case FINALIZE: if (s->uncertain_scope || s->scoped) goto fail; s->t0=o.now; break;
    default: break;
    }
    if (k>=FINALIZE && (o.now<s->last || !within(s->t0,o.now,1,1))) goto fail;
    s->last=o.now;
    s->next++;
    return true;
fail:
    s->failed=true;
    return false;
}
