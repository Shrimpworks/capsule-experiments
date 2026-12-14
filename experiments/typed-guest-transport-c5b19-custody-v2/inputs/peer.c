#include "peer.h"

// Synthetic intervals in ns. Never silently raise or clamp inherited limits.
bool bounds(unsigned soft,unsigned hard,unsigned free_slots,unsigned app,unsigned runtime) {
    return soft==4096 && hard==4096 && free_slots>=12 && app<=64 && runtime<=256;
}
bool clock_pair(uint64_t utc0,uint64_t mono0,uint64_t utc,uint64_t first,uint64_t last,uint64_t previous) {
    if (utc<utc0 || utc<previous || first<mono0 || last<first || last-first>10000000) return false;
    uint64_t a=utc-utc0,b=first-mono0;
    return (a>b?a-b:b-a)<=100000000;
}
bool within(uint64_t t0,uint64_t now,uint32_t n,uint32_t d) {
    return n && d && t0 && now>=t0 &&
        (__uint128_t)(now-t0)*n < (__uint128_t)9000000000ULL*d;
}
bool needs_original(enum step step) {
    return step<=DRAINED || step==REDEEM || step==SNAPSHOT;
}
