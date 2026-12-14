//go:build ignore

#include "peer.h"
#include "envelope.h"
#include <assert.h>
#include <stdio.h>
#include <string.h>

static const uint8_t digest[32]={43};

static WaitSample sample(uint64_t now) {
    return (WaitSample){.pid=41,.birth=101,.sequence=7,.waited=41,
        .exclusive=true,.default_chld=true,.fixture_absent=true,.tick=now};
}
static bool run(int fault, uint64_t missing,unsigned mask,bool clean,int loss,uint64_t delay) {
    Session s={0};
    Register book={0};
    for(int k=0;k<DONE;k++){
        Observation o={.proofs=UINT64_MAX,.now=100+k,.lost=loss==k};
        if(k==fault) o.proofs&=~missing;
        if(k==SUPERVISOR) o.close_failures=mask;
        if(k==REAP && !clean) o.proofs&=~BIT(EXACT_STATUS);
        if(k==VERIFY) o.now=100+FINALIZE+delay;
        o.wait=sample(o.now);
        if (k==TRANSFER) assert(persist(&s,true,true,true));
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
            if (s.custody_lost) {
                WaitSample later=sample(s.spawn+7000000000ULL);
                later.waited=0;
                assert(!finish_custody(&s,later) && !s.watchdog);
                later.waited=41;
                assert(!finish_custody(&s,later) && !s.reaped);
            } else if (s.supervisor) {
                assert(s.spawn==100+SUPERVISOR && s.attempted==1023 && s.uncertain==mask);
                WaitSample w=sample(s.spawn+6999999999ULL);
                w.waited=0;
                assert(!finish_custody(&s,w) && !s.watchdog);
                if (clean) {
                    w.waited=41;
                    assert(!finish_custody(&s,w) && !s.watchdog);
                } else {
                    ++w.tick;
                    for (int variant=0;variant<5;variant++) {
                        WaitSample z=w;
                        if (!variant) z.pid=42;
                        if (variant==1) z.exclusive=false;
                        if (variant==2) z.default_chld=false;
                        if (variant==3) z.birth++;
                        if (variant==4) z.sequence++;
                        Session broken=s;
                        assert(!finish_custody(&broken,z) && broken.custody_lost);
                        assert(!finish_custody(&broken,w) && !broken.watchdog);
                        z=w;
                        z.waited=41;
                        assert(!finish_custody(&broken,z) && !broken.reaped);
                    }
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
    for (int i=0;i<3;i++) {
        Session s={.next=REAP,.supervisor=true,.pid=41,.birth=101,.sequence=7,
                   .spawn=100,.last=110,.stopped=true};
        Observation o={.now=i==0?120:130,.wait=sample(130),.proofs=UINT64_MAX};
        assert(advance(&s,NULL,digest,REAP,o)==(i!=0));
        o.now=i==2?131:121;
        assert(advance(&s,NULL,digest,FINALIZE,o)==(i==2));
        assert(i==2?s.t0==131:s.failed && !s.t0);
    }
    for (int i=0;i<7;i++) {
        Session s={.supervisor=true,.spawn=1,.pid=41,.birth=101,.sequence=7};
        WaitSample w=sample(10);
        if (i==0) w.error=1;
        if (i==1) w.waited=-1;
        if (i==2) w.waited=42;
        if (i==3) w.fixture_absent=false;
        if (i==4) w.status=1;
        if (i==5) w.tick=7000000001ULL;
        if (i==6) w.default_chld=false;
        assert(!finish_custody(&s,w));
        assert(s.reaped==(i>=3 && i<=5));
    }
    for (int i=0;i<3;i++) {
        Session s={.next=TRANSFER};
        assert(!persist(&s,i!=0,i!=1,i!=2));
        assert(s.presented && !s.durable && !s.issued && !persist(&s,true,true,true));
    }
    for (int k=LOCK;k<=FIXTURE;k++) {
        Session s={.supervisor=true,.next=k,.scoped=true,.locked=true};
        Observation o={.proofs=UINT64_MAX};
        assert(!worker_scope(&s,true,false));
        assert(!advance(&s,NULL,digest,k,o) && s.failed && !s.child);
        assert(balance(&s,true) && !balance(&s,true) && s.uncertain_scope);
    }
    for (int leak=0;leak<2;leak++) {
        Session s={.child=true,.supervisor=true,.locked=true,.next=STOP,.pid=41,.birth=101,.sequence=7,.spawn=1};
        Register book={0}; Observation o={.proofs=UINT64_MAX,.now=2,.wait=sample(2)};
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
        o.wait=sample(o.now);
        for(int j=0;j<=k;j++) {
            if(j==TRANSFER) assert(persist(&s,true,true,true));
            assert(advance(&s,&r,digest,j,o));
        }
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
