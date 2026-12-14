#include "clock.h"
#include <mach/mach_time.h>

bool clock_init(Clock *c, uint32_t n, uint32_t d) {
    if (!n || !d) return false;
    *c=(Clock){.numer=n,.denom=d};
    return true;
}
bool continuous_init(Clock *c) {
    mach_timebase_info_data_t info;
    return mach_timebase_info(&info)==KERN_SUCCESS &&
           clock_init(c,info.numer,info.denom);
}
uint64_t continuous_tick(void) { return mach_continuous_time(); }

bool sample_tick(Clock *c, uint64_t now) {
    if (!c->numer || !c->denom || !now || now<c->watermark) c->failed=true;
    if (c->failed) return false;
    c->watermark=now;
    return true;
}

// Tick delta * numerator fits in 96 bits. A uint32 millisecond limit
// multiplied by 10^6 and the denominator fits in 84 bits.
typedef __uint128_t Wide;
int elapsed(const Clock *c,uint64_t start,uint64_t now,uint32_t ms) {
    if (c->failed || !c->numer || !c->denom || !start || now<start) return 2;
    Wide a=(Wide)(now-start)*c->numer;
    Wide b=(Wide)ms*1000000*c->denom;
    return (a>b)-(a<b);
}
bool deadline(const Clock *c,uint64_t start,uint32_t ms,uint64_t *out) {
    if (c->failed || !c->numer || !c->denom || !start) return false;
    Wide product=(Wide)ms*1000000*c->denom;
    // Reject an inexact wall anchor instead of silently rounding the policy.
    if (product%c->numer) return false;
    Wide ticks=product/c->numer;
    if (ticks>UINT64_MAX-start) return false;
    *out=start+(uint64_t)ticks;
    return true;
}
#ifdef C519_CLOCK_TEST
#include <assert.h>
static void clock_cases(uint32_t n,uint32_t d,uint64_t ms) {
    Clock c={0};
    assert(clock_init(&c,n,d));
    uint64_t t;
    for (unsigned k=1000;k<=1200;k+=200) {
        assert(deadline(&c,1,k,&t) && t==1+k*ms);
        assert(elapsed(&c,1,t-1,k)==-1 && elapsed(&c,1,t,k)==0 && elapsed(&c,1,t+1,k)==1);
    }
    assert(!deadline(&c,UINT64_MAX-1,1200,&t));
    assert(sample_tick(&c,12) && sample_tick(&c,12) && !sample_tick(&c,11));
    assert(!sample_tick(&c,13));
}
int main(void) {
    Clock c={0};
    assert(!clock_init(&c,0,1) && !clock_init(&c,1,0));
    clock_cases(125,3,24000);
    clock_cases(1,1,1000000);
    clock_cases(1000,1,1000);
    assert(clock_init(&c,UINT32_MAX,1));
    assert(elapsed(&c,1,UINT64_MAX,1200)==1);
    assert(elapsed(&c,2,1,1200)==2);
    return 0;
}
#endif
