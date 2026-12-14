//go:build ignore

#include "peer.h"
#include "envelope.h"
#include <assert.h>
#include <stdio.h>
#include <string.h>

static const uint8_t digest[32]={43};

static bool run(int fault, uint64_t missing,unsigned mask,bool clean,int loss,uint64_t delay) {
    Session s={0};
    Register book={0};
    for(int k=0;k<DONE;k++){
        Observation o={.proofs=UINT64_MAX,.now=100+k,.lost=loss==k};
        if(k==fault) o.proofs&=~missing;
        if(k==SUPERVISOR) o.close_failures=mask;
        if(k==REAP && !clean) o.proofs&=~BIT(EXACT_STATUS);
        if(k==VERIFY) o.now=100+FINALIZE+delay;
        bool accepted=advance(&s,&book,digest,k,o);
        if (accepted && k==FIXTURE) {

            assert(worker_scope(&s,true,true));
        }
        if (accepted && k==STOP) {
            assert(s.scoped && s.stopped && worker_scope(&s,false,true));
        }
        if(!accepted) {
            assert(!advance(&s,&book,digest,k,o));
            if(loss>=SUPERVISOR && loss<=FINALIZE)
                assert(s.stopped && s.reaped);
            if (s.supervisor) {
                assert(s.spawn==100+SUPERVISOR && s.attempted==1023 && s.uncertain==mask);
                WaitSample w={.pid=41,.tick=s.spawn+6999999999ULL,
                    .exclusive=true,.still_running=true};
                assert(!finish_custody(&s,w) && !s.watchdog);
                if (clean) {
                    w.authoritative=true;
                    w.fixture_absent=true;
                    w.still_running=false;
                    assert(finish_custody(&s,w) && !s.watchdog);
                    assert(!finish_custody(&s,w));
                } else {
                    ++w.tick;
                    w.pid=42;
                    assert(!finish_custody(&s,w) && !s.watchdog);
                    w.pid=41;
                    w.exclusive=false;
                    assert(!finish_custody(&s,w) && !s.watchdog);
                    w.exclusive=true;
                    assert(!finish_custody(&s,w) && s.watchdog);
                    assert(!finish_custody(&s,w) && s.watchdog);
                }
                assert(s.reaped==clean && s.supervisor!=clean && s.failed && !s.redeemed);
            }
            if(k<DRAINED) assert(!s.supervisor);
            return false;
        }
    }
    return s.next==DONE && book.spent && s.redeemed && s.reaped;
}

int main(void) {
    for (int leak=0;leak<2;leak++) {
        Session s={.child=true,.supervisor=true,.locked=true,.next=STOP};
        Register book={0}; Observation o={.proofs=UINT64_MAX,.now=1};
        assert(worker_scope(&s,true,leak)==(bool)leak);
        if (!leak) assert(!worker_scope(&s,true,true));
        assert(advance(&s,&book,digest,STOP,o) && s.stopped);
        assert(advance(&s,&book,digest,REAP,o) && s.reaped);
        assert(!advance(&s,&book,digest,FINALIZE,o) && !s.redeemed);
    }

    for (int late=0;late<4;late++) {
        Transfer t={.writers=8};
        assert(deliver(&t,COPY) && deliver(&t,ENQUEUE));
        if (late!=1) assert(deliver(&t,DROP_LOCAL));
        if (late!=2) assert(deliver(&t,SEND_BARRIER));
        assert(deliver(&t,RETURN_CALLBACK));
        if (late!=3) assert(deliver(&t,RECEIPT));
        assert(deliver(&t,ACK)==(late==0));
        assert(!deliver(&t,ACK));
    }
    Transfer delayed={.writers=8};
    assert(deliver(&delayed,COPY) && deliver(&delayed,ENQUEUE));
    assert(deliver(&delayed,RETURN_CALLBACK) && deliver(&delayed,RECEIPT));
    assert(!delayed.ack && deliver(&delayed,SEND_BARRIER));
    assert(!delayed.ack && deliver(&delayed,DROP_LOCAL) && deliver(&delayed,ACK));

    for(unsigned i=0;i<2048;i++)
        assert(run(-1,0,i>>1,i&1,-1,100)==(i==1));
    for(int k=0;k<DONE;k++) {
        for(unsigned b=0;b<PROOFS;b++)
            if(required(k)&BIT(b)) assert(!run(k,BIT(b),0,true,-1,100));
        Session s={0}; Register r={0}; Observation o={.proofs=UINT64_MAX,.now=123};
        for(int j=0;j<=k;j++) assert(advance(&s,&r,digest,j,o));
        assert(!advance(&s,&r,digest,k,o));
        assert(run(-1,0,0,true,k,100)==(k>SNAPSHOT));
    }
    Register book={0};
    assert(!consume(&book,digest,false));
    assert(!consume(&book,digest,true));
    assert(!run(-1,0,0,true,-1,9000000000ULL));
    assert(run(-1,0,0,true,-1,8999999999ULL));
    assert(!within(4,3,1,1) && !within(1,UINT64_MAX,UINT32_MAX,1));
    assert(bounds(4096,4096,12,64,256));
    for(unsigned i=0;i<=65537;i++)
        assert(bounds(i,i,12,64,256)==(i==4096));
    assert(!bounds(4096,4097,12,64,0) && !bounds(4096,4096,11,64,1));
    assert(!bounds(4096,4096,12,65,0) && !bounds(4096,4096,12,0,257));
    assert(clock_pair(1,1,10,10,11,9));
    assert(!clock_pair(1,1,10,10,11,11));
    assert(!clock_pair(1,1,10,10,10000011,9));
    assert(!clock_pair(1,1,100000011,10,11,9));
    uint8_t byte=0;
    assert(ceremony("ff",2,&byte,1) && byte==255);
    assert(!ceremony("0A",2,&byte,1) && !ceremony("0",1,&byte,1));
    puts("PASSED v2 state, loss, closure, replay, time and 2048 handoff histories");
}
