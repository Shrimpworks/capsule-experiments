#include "peer.h"

bool worker_scope(Session *s,bool begin,bool same_store) {
    if (!s->child || !s->locked || s->failed || !same_store ||
        s->uncertain_scope || begin==s->scoped) {
        s->uncertain_scope=true;
        return false;
    }
    s->scoped=begin;
    return true;
}
bool balance(Session *s,bool confirmed) {
    if (!s->scoped || s->cleanup_attempted) return false;
    s->cleanup_attempted=true;
    if (confirmed) s->scoped=false;
    else s->uncertain_scope=true;
    return confirmed;
}
// Model only the worker's access intervals. No bookmark API calls.
bool scope_change(Session *s,enum step k) {
    if (s->uncertain_scope && k!=REAP) return false;
    switch(k) {
    case LOCK:
        if (s->locked || s->scoped || !s->supervisor) return false;
        s->scoped=s->locked=true;
        return true;
    case REVOKE:
        if (!s->scoped || !s->locked) return false;
        s->scoped=false;
        return true;
    case FIXTURE: return !s->scoped && s->locked;
    case REAP:
        if (s->scoped) s->uncertain_scope=true;
        s->locked=false;
        return true;
    default: return false;
    }
}
