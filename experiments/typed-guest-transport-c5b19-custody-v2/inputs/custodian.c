#include "peer.h"

bool deliver(Transfer *t,enum delivery event) {
    if (t->latched || t->ack) return false;
    switch(event) {
    case COPY:
        if (t->writers!=8 || t->queued) break;
        t->queued=8;
        t->writers=0;
        return true;
    case ENQUEUE:
        if (t->writers || t->queued!=8) break;
        t->queued=16;
        return true;
    case DROP_LOCAL:
        if (t->queued!=16 || t->copies_gone) break;
        t->copies_gone=true;
        return true;
    case RETURN_CALLBACK:
        if (t->queued!=16 || t->callback_done) break;
        t->callback_done=true;
        return true;
    case SEND_BARRIER:
        if (t->queued!=16 || t->barrier) break;
        t->barrier=true;
        return true;
    case RECEIPT:
        if (!t->callback_done || t->received) break;
        t->received=8;
        return true;
    case ACK:
        if (t->received!=8 || !t->copies_gone || !t->barrier || t->writers) break;
        t->queued=0;
        t->ack=true;
        return true;
    }
    t->latched=true;
    return false;
}

// One volatile instance. No reconstitution from a disk marker.
bool service_step(Session *s,enum step k) {
    if (k==HELLO) {
        if (s->activated) return false;
        s->activated=true;
    }
    if (!s->activated) return false;
    if (k==TRANSFER) {
        if (s->issued) return false;
        s->issued=true;
    }
    if (k==REDEEM) {
        if (!s->issued || !s->reaped || s->redeemed || s->locked || s->scoped) return false;
        s->redeemed=true;
    }
    return k!=SNAPSHOT || s->redeemed;
}
