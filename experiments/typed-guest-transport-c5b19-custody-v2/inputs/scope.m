#include "peer.h"

bool worker_scope(Session *s,bool begin,bool same_store) {
    if (!s->child || !s->locked || s->failed || !same_store || begin==s->scoped)
        return false;
    s->scoped=begin;
    return true;
}
// Model only the worker's access intervals. No bookmark API calls.
bool scope_change(Session *s,enum step k) {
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
        s->scoped=s->locked=false;
        return true;
    default: return false;
    }
}
