// Gate 3 implementation only. No standalone native entry point or run authority.
// C519_SIM compiles out process and disk effects including all D2 syscalls.
#include "clock.h"
#include "protocol.h"
#include <CommonCrypto/CommonDigest.h>
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <pthread.h>
#include <signal.h>
#include <spawn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

#ifdef C519_SIM
#define C519_CHECK
#define main d2_unit_driver
#define elapsed d2_elapsed
#include "protocol.c"
#undef elapsed
#undef main
#endif

enum { CONTROL=32768, WORKER=1024, HARNESS=64, OTHER=512, PAIRS=6999 };
typedef struct { uint8_t v[256]; } Slot;
typedef struct {
    Slot *slots;
    unsigned count, cap, number, pairCount, other;
    Clock clock;
    uint8_t digest[32];
    bool failed;
    Slot discard;
    Request requests[3];
    Reply replies[3];
    unsigned nreq, nrep;
    Cancel accepted;
    bool captured_cancel;
    int log;
} Trace;
static Slot control_slots[CONTROL],worker_slots[WORKER];
typedef struct {
    Bindings bindings;
    uint8_t fixture[32], supervisor[32], operations[2][16];
    uint8_t kind,site;
    unsigned delay;
} Frozen;
typedef struct {
    Trace tr;
    int request, reply, cancel, gate, gate_read;
    long cap;
    Control state;
    Frozen cfg;
    Reader incoming, cancellation;
    uint8_t identity[32];
    uint64_t endpoint, start, action, force, wall, creation, sequence, drain_start, applied;
    pid_t created_pid;
    bool bound;
    pid_t child;
    bool custody, started, signalled, stopped, absent, late, broken;
    unsigned interruptions;
    uint64_t shutdown_tick, eof_tick;
    uint8_t guard_checks;
    bool reply_eof;
} Loop;
typedef struct {
    Trace tr;
    int request, reply, directory;
    long cap;
    Frozen cfg;
    Request active;
} Storage;
static Loop ctl;
static Storage storage;

#ifdef C519_SIM
// Only the test scheduler sees both endpoints. Storage advances its own
// virtual clock and can offer a reply only at its delivery tick.
static struct {
    const char *name;
    uint64_t now, worker, due, cancel_at, read_tick;
    unsigned polls,signals,spawns,starts,waits,flushes,write_calls,fragments;
    bool nonblocking_reply;
    Request queued;
    Reply ready;
    Cancel ingress;
    bool queue, available, blocked, cancelled, closed, hung, eof, once;
} sim;
static bool scenario(const char *s) { return !strcmp(sim.name,s); }
#endif
static uint64_t tick(Trace *t) {
#ifdef C519_SIM
    uint64_t v=t->number==2 ? sim.worker : sim.now;
#else
    uint64_t v=continuous_tick();
#endif
    if (!sample_tick(&t->clock,v)) t->failed=true;
    return v;
}
static void be(uint8_t *p,uint64_t value,int size) {
    while (size) { p[--size]=(uint8_t)value; value>>=8; }
}
static bool setup_trace(Trace *t,Slot *slots,unsigned cap,unsigned number,
                        const Frozen *f,Clock clock,int log) {
    *t=(Trace){.slots=slots,.cap=cap,.number=number,.clock=clock,.log=log};
    return CC_SHA256(&f->bindings,240,t->digest)!=NULL;
}
static uint8_t *emit(Trace *t,unsigned kind,uint64_t at) {
    if (!sample_tick(&t->clock,at) || t->count>=t->cap) t->failed=true;
    if (t->number==1) {
        if (kind==23) { if (++t->pairCount>PAIRS) t->failed=true; }
        else if (kind!=24 && ++t->other>OTHER) t->failed=true;
    }
    if (t->failed) return t->discard.v;
    uint8_t *p=t->slots[t->count++].v;
    memset(p,0,256);
    memcpy(p,"C5EV\1",5);
    p[5]=(uint8_t)t->number;
    be(p+6,kind,2);
    be(p+8,t->count,8);
    be(p+16,at,8);
    be(p+32,t->clock.numer,4);
    be(p+36,t->clock.denom,4);
    memcpy(p+40,t->digest,32);
    return p;
}
static uint8_t *event(Loop *c,unsigned kind,uint64_t at) {
    uint8_t *p=emit(&c->tr,kind,at);
    if (kind==11 || (kind>=20 && kind<=25)) {
        memcpy(p+128,c->identity,32);
        be(p+160,c->child,4);
    }
    return p;
}
static void result(uint8_t *p,int value,int err) {
    be(p+164,(uint32_t)value,4);
    be(p+168,(uint32_t)err,4);
}
static uint8_t *transaction(Trace *t,unsigned kind,const Request *r,const Reply *a) {
    uint8_t *p=emit(t,kind,tick(t));
    memcpy(p+72,r->bytes+280,24);
    if (!CC_SHA256(r->bytes+8,389,p+96) || !CC_SHA256(r->bytes+305,68,p+214))
        t->failed=true;
    if (a) {
        p[180]=a->bytes[65];
        if (kind!=27) memcpy(p+182,a->bytes+66,32);
    }
    return p;
}
static bool flush_trace(Trace *t) {
    if (t->failed) return false;
#ifdef C519_SIM
    if (t->number==1) { assert(!ctl.custody); sim.flushes++; }
    return true;
#else
    // Each lane has a separate preopened evidence file. Fixed offsets for
    // sidecars let a later snapshot extend an earlier pre-fault prefix.
    off_t off=(off_t)t->cap*256;
    size_t len=t->count*256;
    uint8_t counts[8]={0};
    be(counts,t->count,4);
    counts[4]=t->nreq;
    counts[5]=t->nrep;
    counts[6]=t->captured_cancel?1:0;
    return pwrite(t->log,t->slots,len,0)==(ssize_t)len &&
           pwrite(t->log,t->requests,sizeof t->requests,off)==sizeof t->requests &&
           pwrite(t->log,t->replies,sizeof t->replies,off+sizeof t->requests)==sizeof t->replies &&
           pwrite(t->log,&t->accepted,57,off+sizeof t->requests+sizeof t->replies)==57 &&
           pwrite(t->log,counts,8,off+sizeof t->requests+sizeof t->replies+57)==8 &&
           fsync(t->log)==0;
#endif
}
static bool fault_edge(uint8_t kind,uint8_t site,unsigned delay) {
    Storage *w=&storage;
    if (kind!=w->active.bytes[304] || site!=w->cfg.site || delay!=w->cfg.delay) return false;
    uint8_t *p=transaction(&w->tr,26,&w->active,NULL);
    be(p+172,site,4);
    if (!flush_trace(&w->tr)) { w->tr.failed=true; return false; }
#ifdef C519_SIM
    sim.worker+=24000ULL*delay;
#endif
    return true;
}
static bool pause_ms(unsigned ms) {
#ifdef C519_SIM
    sim.now+=24000ULL*ms;
    return true;
#else
    struct timespec duration={ms/1000,(long)(ms%1000)*1000000};
    return !ms || nanosleep(&duration,NULL)==0;
#endif
}
static bool enroll(Storage *w) {
    // D is a transport drop here. Retain the real settled outcome before
    // suppressing delivery. E/F are control-only injection sites.
    bool internal=w->cfg.site>=1 && w->cfg.site<=3;
    return c519_bind(w->directory,&w->cfg.bindings,internal?w->cfg.kind:0,
                     internal?w->cfg.site:0,internal?w->cfg.delay:0,fault_edge);
}
static bool service(Storage *w, Request r) {
    Trace *t=&w->tr;
    if (t->nreq>=3) return false;
    w->active=t->requests[t->nreq++]=r;
    uint8_t k=r.bytes[304];
    bool drop=w->cfg.kind==k && w->cfg.site==4;
    Reply a;
#ifdef C519_SIM
    assert(writes<3 && c519_record(&rec[writes],&w->cfg.bindings,&r));
    if (scenario("identityFail") && k==2) failure=2;
    if (scenario("identityFail") && k==3) failure=0;
    if (scenario("terminalFail") && k==3) failure=2;
    if (sim.blocked && k==w->cfg.kind) {
        if (w->cfg.site>=2) visible=rec[writes];
        sim.hung=true;
        return fault_edge(k,w->cfg.site,0);
    }
#endif
    if (!c519_worker(r.bytes,397,&a)) return false;
    if (drop) {
        if (!fault_edge(k,4,w->cfg.delay)) return false;
#ifndef C519_SIM
        if (!pause_ms(w->cfg.delay)) return false;
#endif
    }
    transaction(t,27,&r,&a);
    if (drop) return !t->failed;
    if (t->nrep>=3 || t->failed) return false;
    t->replies[t->nrep++]=a;
    transaction(t,5,&r,&a);
#ifdef C519_SIM
    assert(sim.nonblocking_reply);
    sim.write_calls++;
    int n=98;
    if (k==2) {
        if (scenario("replyAgain")) { n=-1; errno=EAGAIN; }
        if (scenario("replyPipe")) { n=-1; errno=EPIPE; }
        if (scenario("replyShort")) n=97;
        if (scenario("replyZero")) n=0;
    }
    if (n==98) {
        sim.ready=a;
        sim.due=sim.worker;
        sim.available=true;
    }
#else
    int n=(int)write(w->reply,&a,sizeof a);
#endif
    int err=n<0?errno:0;
    result(transaction(t,6,&r,&a),n,err);
    return n==98 && !t->failed;
}
// One outstanding atomic submission, possibly delivered across short
// reads. Probe one extra byte to refuse excess without trusting a length.
static int next_request(Storage *w, Request *r) {
    Reader reader={0};
    while (reader.used<397) {
        uint8_t raw[398];
        size_t left=397-reader.used;
#ifdef C519_SIM
        ssize_t n=(ssize_t)left;
        bool cut=scenario("workerPartialEOF") && sim.queued.bytes[304]==2;
        if (cut && reader.used) n=0;
        else if ((cut || scenario("splitWorker")) && !reader.used) {
            n=17;
            sim.fragments++;
        }
        memcpy(raw,sim.queued.bytes+reader.used,(size_t)n);
        if (scenario("workerExcess") && sim.queued.bytes[304]==2) n++;
#else
        ssize_t n=read(w->request,raw,left+1);
#endif
        if (!n && !reader.used) return 0;
        if (n<=0 || !c519_feed(&reader,397,raw,(size_t)n)) return -1;
    }
    return c519_decode(r,&w->cfg.bindings,reader.bytes,397)?1:-1;
}
#ifndef C519_SIM
static void *storage_loop(void *arg) {
    Storage *w=arg;
    bool ok=enroll(w);
    while (ok) {
        Request r;
        int state=next_request(w,&r);
        if (!state) break;
        ok=state>0 && service(w,r);
    }
    if (!ok) emit(&w->tr,28,tick(&w->tr));
    if (!flush_trace(&w->tr)) return NULL; // no EOF acknowledgement
    close(w->request);
    close(w->reply);
    return NULL;
}
#endif

// Poll and read one bounded remainder. Consumed cancellation and EOF never
// remain in a poll set. The simulation replaces only the endpoint effects.
static void retire(int *fd) {
#ifndef C519_SIM
    if (*fd>=0) close(*fd);
#else
    if (fd==&ctl.request) sim.closed=true;
#endif
    *fd=-1;
}
static bool receive(Loop *c,int *fd,Reader *r,size_t size,short flags,bool shutdown) {
    if (!flags) return true;
    if (flags&(POLLERR|POLLNVAL)) { retire(fd); return false; }
    uint8_t bytes[99];
    size_t left=size-r->used;
    if (!left || left>sizeof bytes) return false;
#ifdef C519_SIM
    ssize_t n=(ssize_t)left;
    if (*fd==c->cancel && scenario("cancelEOF")) n=0;
    else if (*fd==c->cancel) {
        memcpy(bytes,sim.ingress.bytes+r->used,left);
        if ((scenario("splitCancel") || scenario("cancelPartialEOF")) && !r->used) { n=8; sim.fragments++; }
        else if (scenario("cancelPartialEOF")) n=0;
        else sim.cancelled=true;
        if (scenario("repeated")) n++;
    } else if (sim.available) {
        memcpy(bytes,sim.ready.bytes+r->used,left);
        sim.read_tick=sim.now;
        if ((scenario("splitReply") || scenario("replyPartialEOF")) && !r->used) { n=7; sim.fragments++; }
        else if (scenario("replyPartialEOF")) { n=0; sim.available=false; }
        else sim.available=false;
        if (scenario("excess") && c->child) n++;
        if (scenario("badreply") && c->child) bytes[8]^=1;
    } else n=0;
#else
    ssize_t n=read(*fd,bytes,left+1);
#endif
    if (n<=0) {
        bool clean=n==0 && !r->used && shutdown && fd==&c->reply && !c->state.active;
        if (clean) c->reply_eof=true;
        retire(fd);
        return clean;
    }
    return c519_feed(r,size,bytes,(size_t)n);
}
static bool pump(Loop *c,int timeout,bool shutdown) {
    struct pollfd fds[2]={{c->cancel,POLLIN,0},{c->reply,POLLIN,0}};
    if (c->incoming.used==98) fds[1].fd=-1;
    if (c->cancellation.used==57) fds[0].fd=-1;
#ifdef C519_SIM
    sim.polls++;
    if (scenario("badAfterWall") && c->started && !sim.cancelled) sim.now=c->wall+10;
    if (sim.queue) {
        sim.queue=false;
        sim.worker=sim.now;
        Request r;
        if (next_request(&storage,&r)!=1 || !service(&storage,r)) {
            sim.eof=true;
            sim.available=false;
        }
        if (scenario("pending") || scenario("late")) sim.due=sim.now+24000000;
        if (scenario("pending")) sim.available=false;
    }
    if (scenario("prepPartial") && !c->child) {
        c->cancellation.used=1;
    }
    if (scenario("prepError") && !c->child) fds[0].revents=POLLERR;
    if (scenario("cancelEOF") && c->custody && c->cancel>=0) {
        fds[0].revents=POLLHUP;
    }
    if (scenario("regress") && c->child) { sim.now=99; tick(&c->tr); }
    if (scenario("controlOverflow") && c->child) c->tr.other=OTHER;
    if (scenario("cancelPrepLate") && !sim.cancelled) {
        sim.cancel_at=sim.now;
        sim.due=sim.now+24000000;
    }
    if (scenario("lateReady") && c->child && !sim.cancelled) {
        sim.cancel_at=sim.now;
        sim.due=sim.now+1;
    }
    if ((scenario("repeated") || scenario("cancelFinal")) && c->state.last==2 &&
        !sim.cancelled && !c->started) {
        sim.now++;
        sim.cancel_at=sim.now;
    }
    if ((scenario("prepCancel") || scenario("prepTick")) && !sim.cancelled) sim.cancel_at=sim.now;
    if ((scenario("earlyCancel") || scenario("preSpawnTick")) && c->state.last==1 && !c->child && !sim.cancelled) {
        sim.now++;
        sim.cancel_at=sim.now;
    }
    if (c->child && !sim.cancelled && (scenario("badSetup") || scenario("cancelAtSetup"))) {
        sim.now=sim.cancel_at=c->endpoint+24000000;
        if (scenario("badSetup")) sim.ingress.bytes[8]^=1;
    }
    if (scenario("applyTie") && c->state.last==2 && !sim.cancelled)
        sim.cancel_at=sim.now;
    if (scenario("lateAtSetup") && c->child && !sim.cancelled)
        sim.now=sim.cancel_at=c->endpoint+24000001;
    if (scenario("wake") && c->custody && !sim.once) {
        sim.once=true;
        sim.now++;
        tick(&c->tr);
        c->interruptions++;
        return true;
    }
    if (scenario("storm") && c->custody) {
        tick(&c->tr);
        return ++c->interruptions<=OTHER;
    }
    uint64_t until=sim.now+24000ULL*timeout;
    if (sim.available && fds[1].fd>=0 && sim.due<until) until=sim.due;
    if (!sim.cancelled && sim.cancel_at && sim.cancel_at<until) until=sim.cancel_at;
    if (until>sim.now) sim.now=until;
    if (fds[0].fd>=0 && !sim.cancelled && sim.cancel_at && sim.now>=sim.cancel_at)
        fds[0].revents=POLLIN;
    if (fds[1].fd>=0) {
        if (sim.available && sim.now>=sim.due) fds[1].revents=POLLIN;
        else if (sim.eof || (sim.closed && !sim.hung && !sim.available && !scenario("shutdownHung")))
            fds[1].revents=POLLHUP;
        if ((fds[1].revents&POLLHUP) && scenario("lateEOF")) sim.now=c->drain_start+48000001;
        if ((fds[1].revents&POLLHUP) && scenario("exactEOF")) sim.now=c->drain_start+48000000;
    }
    if (c->custody && scenario("replyEOF") && c->reply>=0) {
        sim.available=false;
        fds[1].revents=POLLHUP;
    }
    if (c->custody && scenario("cancelError") && c->cancel>=0) fds[0].revents=POLLERR;
#else
    // poll has millisecond resolution. Do not round a sub-ms remaining
    // setup or wall interval up to a full tick.
    if (timeout) {
        uint64_t end=c->wall, now=tick(&c->tr);
        if (shutdown) {
            if (!deadline(&c->tr.clock,c->drain_start,2000,&end)) return false;
        } else if (!c->started && !deadline(&c->tr.clock,c->endpoint,1000,&end)) return false;
        if (now>=end || elapsed(&c->tr.clock,now,end,1)<0) timeout=0;
    }
    int n=poll(fds,2,timeout);
    if (n<0) {
        if (errno!=EINTR) return false;
        tick(&c->tr);
        return ++c->interruptions<=OTHER && timeout!=0;
    }
#endif
    if (fds[0].revents) {
        // The harness writes one complete atomic frame. Each successful
        // fragment advances the bound. Missing remainder is a fixture fault.
        do {
            if (!receive(c,&c->cancel,&c->cancellation,57,fds[0].revents,shutdown))
                return false;
        } while (c->cancellation.used<57);
        retire(&c->cancel);
        memcpy(&c->tr.accepted,c->cancellation.bytes,57);
        c->tr.captured_cancel=true;
        if (!c519_cancel_once(&c->state,c->cancellation.bytes,57)) {
            event(c,28,tick(&c->tr));
            return false;
        }
        c->action=tick(&c->tr);
        event(c,12,c->action);
#ifdef C519_SIM
        if (scenario("prepTick") || scenario("preSpawnTick")) sim.now++;
#endif
        // Keep ties outside the accepted D1 grammar from producing a
        // successful local result, even with an earlier identity reply.
        if ((!c->state.active && c->applied && c->action<=c->applied) ||
            (c->started && c->action<=c->start) ||
            elapsed(&c->tr.clock,c->started?c->start:c->endpoint,c->action,1000)>=0)
            c->broken=true;
    }
    if (c->cancellation.used && c->cancellation.used<57) return false;
    // Keep the reply unread while stop has precedence. A later read is
    // recorded immediately, independently of the settlement decision.
    bool stop_ready=!shutdown && (c->cancellation.used==57 ||
                   elapsed(&c->tr.clock,c->started?c->start:c->endpoint,
                           tick(&c->tr),1000)>=0);
#ifdef C519_SIM
    if (scenario("reverse")) stop_ready=false;
#endif
    if (stop_ready) return !c->tr.failed;
    if (!receive(c,&c->reply,&c->incoming,98,fds[1].revents,shutdown)) return false;
    if (c->incoming.used && !c->state.active) return false;
    if (c->incoming.used==98 && fds[1].revents) {
        if (c->tr.nrep>=3) return false;
        Reply *received=&c->tr.replies[c->tr.nrep++];
        memcpy(received,c->incoming.bytes,98);
        transaction(&c->tr,7,&c->state.pending,received);
#ifdef C519_SIM
        assert(c->tr.clock.watermark==sim.read_tick);
#endif
    }
    return !c->tr.failed;
}
static bool submit(Loop *c,uint8_t kind) {
    Trace *t=&c->tr;
    if (t->nreq>=3 || t->failed || (kind==3 && !c->absent)) return false;
    Fields f={.generation=c->state.generation+1,.kind=kind,.candidate={1}};
    memcpy(f.operation,kind==1?c->cfg.bindings.bytes+224:c->cfg.operations[kind-2],16);
    if (kind==2 || (kind==3 && c->state.confirmed)) {
        f.candidate[1]=1;
        memcpy(f.candidate+2,c->identity,32);
    }
    if (kind==3) {
        memcpy(f.candidate+34,c->identity,32);
        f.candidate[66]=1;
        f.candidate[67]=c->late?2:1;
    }
    Request *r=&t->requests[t->nreq];
    if (!c519_request(r,&c->cfg.bindings,&f) || !c519_begin(&c->state,r->bytes,397)) return false;
    t->nreq++;
    transaction(t,3,r,NULL);
    if (t->failed) return false;
#ifdef C519_SIM
    assert(!sim.queue && !sim.available);
    int n=scenario("broken") && kind==2?396:397;
    if (n==397) { sim.queued=*r; sim.queue=true; }
    if (kind==2 && (scenario("tie") || scenario("stuck") || scenario("reverse")))
        sim.cancel_at=sim.now;
#else
    int n=(int)write(c->request,r,397);
#endif
    int err=n<0?errno:0;
    result(transaction(t,4,r,NULL),n,err);
    return n==397 && !t->failed;
}
static int settle(Loop *c) {
    Trace *t=&c->tr;
    if (!c->state.active || c->incoming.used!=98 || !t->nrep) return 0;
    Reply *a=&t->replies[t->nrep-1];
    c->incoming=(Reader){0};
    bool ok=c519_settle(&c->state,a->bytes,98);
    transaction(t,8,&c->state.pending,a)[181]=ok?1:2;
    c->applied=t->clock.watermark;
    if (!ok || a->bytes[65]!=1) c->broken=true;
    return ok&&!t->failed?a->bytes[65]:0;
}
static bool ingress(Loop *c) {
    return c->state.cancelled;
}
static bool prepare(Loop *c) {
    event(c,1,c->endpoint);
    if (!submit(c,1)) { c->broken=true; return false; }
    for (;;) {
        if (!pump(c,1,false)) { c->broken=true; return false; }
        uint64_t now=tick(&c->tr);
        if (ingress(c)) {
            be(event(c,19,tick(&c->tr))+24,c->action,8);
            c519_expire_preparation(&c->state);
            return false;
        }
        if (elapsed(&c->tr.clock,c->endpoint,now,1000)>=0) {
            be(event(c,2,now)+24,c->endpoint,8);
            c519_expire_preparation(&c->state);
            return false;
        }
        if (c->incoming.used==98) {
            int outcome=settle(c);
            if (!outcome) c->broken=true;
            return outcome==1 && !c->broken;
        }
    }
}
#ifndef C519_SIM
// The later harness must verify the immutable fixture and private cwd,
// descriptor provenance, exclusive waiter and default signal dispositions.
// These objects are constructed before the final deadline check.
static posix_spawnattr_t attrs;
static posix_spawn_file_actions_t actions;
static bool configure_spawn(Loop *c) {
    sigset_t empty,defaults;
    sigemptyset(&empty);
    sigemptyset(&defaults);
    sigaddset(&defaults,SIGALRM);
    short flags=POSIX_SPAWN_CLOEXEC_DEFAULT|POSIX_SPAWN_SETSIGMASK|POSIX_SPAWN_SETSIGDEF;
    if (posix_spawnattr_init(&attrs) || posix_spawnattr_setflags(&attrs,flags) ||
        posix_spawnattr_setsigmask(&attrs,&empty) ||
        posix_spawnattr_setsigdefault(&attrs,&defaults) ||
        posix_spawn_file_actions_init(&actions)) return false;
    for (int i=0;i<3;i++)
        if (posix_spawn_file_actions_addopen(&actions,i,"/dev/null",O_RDWR,0)) return false;
    return !posix_spawn_file_actions_adddup2(&actions,c->gate_read,3);
}
#endif
// A successful spawn or a positive PID alone cannot establish this binding.
static bool same_child(const Loop *c) {
    uint8_t expected[32];
    static const uint8_t empty[32]={0};
    return c->bound && c->custody && c->child>0 && c->child==c->created_pid &&
           memcmp(c->identity,empty,32) &&
           c519_identity(expected,c->cfg.bindings.bytes+80,c->created_pid,
                          c->sequence,c->creation,c->cfg.fixture) &&
           !memcmp(c->identity,expected,32);
}
// A query can invalidate the exclusive-wait premise. It cannot prove the
// absence of another waiter. Native release still requires linked review.
static bool waiter_premise(Loop *c,unsigned stage) {
    struct sigaction sa={0};
    bool sole=true;
#ifdef C519_SIM
    sa.sa_handler=scenario("changedCHLD") ||
        (stage==2 && scenario("changedAfterProbe")) || (stage==8 && scenario("changedAtReap")) ? SIG_IGN : SIG_DFL;
    if (scenario("autoReap")) sa.sa_flags=SA_NOCLDWAIT;
    sole=!scenario("competingWaiter");
#else
    if (sigaction(SIGCHLD,NULL,&sa)) return false;
#endif
    if (!sole || sa.sa_handler!=SIG_DFL || (sa.sa_flags&SA_NOCLDWAIT)) return false;
    c->guard_checks|=stage;
    return true;
}
static bool create_child(Loop *c) {
#ifdef C519_SUPERVISOR
    // Check the sealed image before the final ingress and time checks.
    if (!fixture_unchanged()) return false;
#endif
    Trace *t=&c->tr;
    if (!pump(c,0,false)) { c->broken=true; return false; }
    if (ingress(c)) { be(event(c,19,tick(t))+24,c->action,8); return false; }
#ifdef C519_SIM
    if (scenario("expiry")) sim.now+=24000000;
    if (scenario("staleSpawn")) sim.now+=24000001;
#endif
    uint64_t check=tick(t);
    be(event(c,2,check)+24,c->endpoint,8);
    if (c->broken || c->state.closed || t->failed ||
        elapsed(&t->clock,c->endpoint,check,1000)>=0) return false;
    uint64_t call=tick(t);
    if (elapsed(&t->clock,c->endpoint,call,1000)>=0) return false;
    event(c,9,call);
    if (t->failed) return false;
#ifdef C519_SIM
    sim.spawns++;
    int err=scenario("spawnFail")?EAGAIN:0;
    if (!err) c->child=42;
    if (scenario("lateSpawn")) sim.now+=24000001;
#else
    char *argv[]={"fixture",NULL},*env[]={NULL};
    int err=posix_spawn(&c->child,"./fixture",&actions,&attrs,argv,env);
#endif
    uint64_t at=tick(t);
    uint8_t *p=event(c,10,at);
    if (err || c->child<=0) { result(p,-1,err); c->broken=true; return false; }
    c->custody=true;
    retire(&c->gate_read);
    be(p+160,c->child,4);
    result(p,c->child,0);
#ifdef C519_SIM
    if (scenario("badIdentity")) memset(c->cfg.fixture,0,32);
#endif
    c->created_pid=c->child;
    c->creation=at;
    c->sequence=t->count;
    c->bound=!t->failed && c519_identity(c->identity,c->cfg.bindings.bytes+80,
             c->child,c->sequence,at,c->cfg.fixture);
#ifdef C519_SIM
    if (scenario("zeroIdentity")) memset(c->identity,0,32);
    if (scenario("swapIdentity")) c->identity[0]^=1;
#endif
    if (!same_child(c)) { c->broken=true; return false; }
    event(c,11,tick(t));
    c->late=elapsed(&t->clock,c->endpoint,at,1000)>=0;
    return true;
}

static void fatal_stop(Loop *c) {
#ifdef C519_SIM
    if (scenario("fatalTick")) sim.now++;
#endif
    uint64_t service_at=tick(&c->tr);
    if (!c->action || service_at<c->action) c->action=service_at;
    if (c->started && c->wall<=service_at) {
        if (c->wall<c->action) c->action=c->wall;
        c->late|=service_at>c->wall;
        be(event(c,17,service_at)+24,c->wall,8);
    } else {
        if (!c->started) c->late|=elapsed(&c->tr.clock,c->endpoint,service_at,1000)>0;
        event(c,18,service_at);
    }
}
static void control_phase(Loop *c) {
    Trace *t=&c->tr;
    if (c->late || c->broken || !submit(c,2)) {
        if (!c->late) c->broken=true;
        fatal_stop(c);
        return;
    }
    for (;;) {
        if (!pump(c,1,false)) { c->broken=true; fatal_stop(c); return; }
        uint64_t now=tick(t);
#ifdef C519_SIM
        // Negative fixture: replay the wrong ordering deliberately.
        if (scenario("reverse") && c->incoming.used==98) settle(c);
#endif
        // A double trigger outside D1's single-trigger grammar is a
        // failed case. Keep both observations and the earlier anchor.
        if (ingress(c) && elapsed(&t->clock,c->started?c->start:c->endpoint,
                                   c->action,1000)<0) return;
        if (ingress(c)) c->broken=true;
        if (c->started && now>=c->wall) {
            c->action=c->wall;
            c->late=now>c->wall;
            be(event(c,17,now)+24,c->wall,8);
            return;
        }
        if (!c->started && elapsed(&t->clock,c->endpoint,now,1000)>=0) {
            // fatal_stop classifies lateness at actual service.
            fatal_stop(c);
            return;
        }
        if (c->broken || t->failed) { fatal_stop(c); return; }
        if (c->incoming.used!=98) continue;
        int outcome=settle(c);
        if (outcome!=1) {
            if (!outcome) c->broken=true;
            fatal_stop(c);
            return;
        }
#ifdef C519_SIM
        if (scenario("setupAt") || scenario("fatalTick")) sim.now=24000100;
        if (scenario("setupAfter")) sim.now=24000101;
        if (scenario("tieAfter")) sim.now++;
#endif
        if (c->cfg.site==5 && !pause_ms(c->cfg.delay)) c->broken=true;
        if (!pump(c,0,false)) c->broken=true;
        if (ingress(c)) return;
        uint64_t check=tick(t);
        be(event(c,2,check)+24,c->endpoint,8);
        uint64_t start=tick(t);
        int setup=elapsed(&t->clock,c->endpoint,start,1000);
        if (!same_child(c) || c->broken || t->failed || !c->state.confirmed || c->state.active ||
            setup>=0 || !deadline(&t->clock,start,1000,&c->wall)) {
            c->late|=setup>0;
            fatal_stop(c);
            return;
        }
        c->start=start;
        event(c,13,start);
        if (c->cfg.site==6 && !pause_ms(c->cfg.delay)) c->broken=true;
        event(c,14,tick(t));
        if (t->failed || c->broken || !same_child(c)) { c->broken=true; fatal_stop(c); return; }
#ifdef C519_SIM
        sim.starts++;
        int n=scenario("badstart")?0:1;
        if (scenario("wallLate")) sim.now=c->wall+1;
        if (!scenario("normal") && !scenario("wallLate")) sim.cancel_at=sim.now+(scenario("tieAfter")?1:24000);
        if (scenario("startTie")) sim.cancel_at=sim.now;
        if (scenario("badAfterWall")) {
            sim.cancel_at=c->wall+10;
            sim.ingress.bytes[8]^=1;
        }
        if (scenario("badWall") || scenario("cancelAtWall")) {
            sim.cancel_at=c->wall;
            if (scenario("badWall")) sim.ingress.bytes[8]^=1;
        }
#else
        int n=(int)write(c->gate,"G",1);
#endif
        int err=n<0?errno:0;
        result(event(c,15,tick(t)),n,err);
        uint64_t post=tick(t);
        be(event(c,16,post)+24,start,8);
        if (n!=1 || elapsed(&t->clock,c->endpoint,post,1000)>=0) {
            if (n!=1) c->broken=true;
            c->late=true;
            fatal_stop(c);
            return;
        }
        c->started=true;
    }
}
// One exact same-parent WNOHANG observation. Any unexpected result ends
// signalling authority; only a matching terminal status can mark absence.
static int probe(Loop *c,uint64_t *at) {
    if (!c->custody || c->child<=0 || !waiter_premise(c,c->signalled?4:1)) return -1;
    event(c,23,tick(&c->tr));
    int status=0,err=0;
#ifdef C519_SIM
    sim.waits++;
    int n=0;
    if (scenario("echild")) { n=-1; err=ECHILD; }
    else if (scenario("natural")) n=c->child;
    else if (scenario("alarm")) { n=c->child; status=SIGALRM; }
    else if (scenario("waiterr")) { n=-1; err=EIO; }
    else if (sim.signals && ((!scenario("capacity") && !scenario("budget") && !scenario("budgetOver")) || sim.waits==PAIRS)) {
        n=c->child;
        status=scenario("esrch")?0:SIGKILL;
    }
#else
    int n=waitpid(c->child,&status,WNOHANG);
    if (n<0) err=errno;
#endif
    *at=tick(&c->tr);
    uint8_t *p=event(c,24,*at);
    result(p,n,err);
    be(p+176,(uint32_t)status,4);
    if (!n) return 0;
    if (!waiter_premise(c,8)) return -1;
    if (n!=c->child || (!WIFEXITED(status) && !WIFSIGNALED(status))) {
        c->broken=true;
        return -1;
    }
    if (c->signalled ? (!WIFSIGNALED(status) || WTERMSIG(status)!=SIGKILL) :
                         (!WIFEXITED(status) || WEXITSTATUS(status)!=0)) c->broken=true;
    c->custody=false;
    c->absent=true;
#ifdef C519_SIM
    // Test-only pressure on the same loop and writer. The extra setup
    // observations deliberately violate lifecycle grammar. Five normal
    // events remain: absence, terminal request/result and receipt/decision.
    if (scenario("budget") || scenario("budgetOver")) {
        while (c->tr.other<OTHER-5)
            be(event(c,2,*at)+24,c->endpoint,8);
    }
#endif
    event(c,25,*at);
    if (elapsed(&c->tr.clock,c->action,*at,1200)>0 ||
        (c->force && elapsed(&c->tr.clock,c->force,*at,1000)>0)) c->late=true;
    return 1;
}
static void cleanup(Loop *c) {
    Trace *t=&c->tr;
    if (c->stopped || !c->custody) return;
    c->stopped=true;
    be(event(c,19,tick(t))+24,c->action,8);
#ifdef C519_SIM
    if (scenario("actionLate")) sim.now+=1199*24000+1;
    if (scenario("actionExact")) sim.now+=1199*24000;
#endif
    uint64_t previous;
#ifdef C519_SIM
    if (scenario("swapBeforeStop")) c->identity[0]^=1;
#endif
    if (!same_child(c) || probe(c,&previous)!=0 || c->signalled || !same_child(c)) return;
    if (!waiter_premise(c,2)) return;
    c->signalled=true;
    c->force=tick(t);
    event(c,20,c->force);
    event(c,21,tick(t));
#ifdef C519_SIM
    sim.signals++;
    int err=scenario("lost")?EINTR:scenario("esrch")?ESRCH:0;
    int n=err?-1:0;
#else
    int n=kill(c->child,SIGKILL);
    int err=n<0?errno:0;
#endif
    result(event(c,22,tick(t)),n,err);
    if (n) c->broken=true;
    for (unsigned count=1;count<PAIRS;count++) {
        // Wait pacing never needs worker progress or the reply descriptor.
        do {
#ifdef C519_SIM
            sim.now+=scenario("forceLate")?24000001:scenario("forceExact")?24000000:24000;
#else
            if (poll(NULL,0,1)<0 && (errno!=EINTR || ++c->interruptions>OTHER)) {
                c->broken=true;
                return;
            }
#endif
            tick(t);
            if (t->clock.failed) { c->broken=true; return; }
        } while (elapsed(&t->clock,previous,t->clock.watermark,1)<0);
        if (probe(c,&previous)!=0) return;
    }
    c->broken=true;
}
static bool drain(Loop *c,uint64_t boundary) {
    c->drain_start=boundary;
    while (c->state.active) {
        if (elapsed(&c->tr.clock,boundary,tick(&c->tr),2000)>=0) return false;
        if (c->incoming.used==98) return settle(c)!=0;
        if (!pump(c,1,true) || c->reply<0) return false;
    }
    return true;
}
static bool execute(Loop *c) {
    if (prepare(c) && create_child(c)) {
        control_phase(c);
        cleanup(c);
    }
    if (c->custody) return false;
    retire(&c->cancel);
    // Persist the control prefix before waiting for any outstanding result.
    if (!flush_trace(&c->tr)) return false;
    uint64_t after=tick(&c->tr);
    bool ok=drain(c,after);
    if (ok && c->absent && (c->state.last==2 || (c->state.last==1 && c->late))) {
        ok=submit(c,3);
    }
    retire(&c->request);
    uint64_t shutdown=tick(&c->tr);
    c->shutdown_tick=shutdown;
    if (ok) ok=drain(c,shutdown);
    while (ok && c->reply>=0) {
        if (elapsed(&c->tr.clock,shutdown,tick(&c->tr),2000)>=0 ||
            !pump(c,1,true) ||
            elapsed(&c->tr.clock,shutdown,tick(&c->tr),2000)>0) ok=false;
    }
#ifdef C519_SIM
    if (scenario("budgetOver")) event(c,28,tick(&c->tr));
#endif
    if (ok && c->reply_eof) c->eof_tick=c->tr.clock.watermark;
    if (!ok && !c->state.active) event(c,28,tick(&c->tr));
    return flush_trace(&c->tr) && ok && !c->broken && !c->late &&
           c->absent && c->signalled && c->state.last==3 && c->tr.replies[c->tr.nrep-1].bytes[65]==1;
}

static bool init_lanes(const Frozen *cfg,Clock clock,int control_log,int worker_log) {
    Cancel validated;
    static const uint8_t empty[32]={0};
    if (!c519_cancel(&validated,&cfg->bindings) ||
        !memcmp(cfg->fixture,empty,32) || !memcmp(cfg->supervisor,empty,32) ||
        !memcmp(cfg->operations[0],cfg->operations[1],16)) return false;
    for (int i=0;i<2;i++) {
        if (!memcmp(cfg->operations[i],empty,16) ||
            !memcmp(cfg->operations[i],cfg->bindings.bytes+224,16)) return false;
    }
    if (cfg->site>6 || (cfg->delay!=0 && cfg->delay!=800 &&
        cfg->delay!=1200 && cfg->delay!=1600) ||
        ((cfg->site>=1 && cfg->site<=4) ? (cfg->kind!=2 && cfg->kind!=3) :
         (cfg->kind!=0 || (!cfg->site && cfg->delay)))) return false;
    ctl.cfg=storage.cfg=*cfg;
    ctl.state.frozen=cfg->bindings;
    return setup_trace(&ctl.tr,control_slots,CONTROL,1,cfg,clock,control_log) &&
           setup_trace(&storage.tr,worker_slots,WORKER,2,cfg,clock,worker_log);
}
static bool nonblock(int fd) {
#ifdef C519_SIM
    if (fd==storage.reply) sim.nonblocking_reply=true;
    return fd>=0;
#else
    int flags=fcntl(fd,F_GETFL);
    return flags>=0 && fcntl(fd,F_SETFL,flags|O_NONBLOCK)==0;
#endif
}
static bool configure_io(Loop *c,Storage *w) {
    return nonblock(c->request) && nonblock(c->reply) && nonblock(c->cancel) &&
           nonblock(c->gate) && nonblock(w->reply);
}
#ifndef C519_SIM
static bool endpoints(int *rd,int *wr,size_t frame,long *bound) {
    int fds[2];
    if (pipe(fds)) return false;
    *rd=fds[0]; *wr=fds[1];
    *bound=fpathconf(*wr,_PC_PIPE_BUF);
    return *rd>=3 && *wr>=3 && *bound>=(long)frame && frame<=512 &&
           !fcntl(*wr,F_SETNOSIGPIPE,1) && !fcntl(*rd,F_SETFD,FD_CLOEXEC) &&
           !fcntl(*wr,F_SETFD,FD_CLOEXEC);
}
// Internal D4 entry boundary. Only a single, freshly started Supervisor
// may invoke this after the harness has established the frozen premises.
// The harness creates the separate cancellation channel and owns its writer.
int c519_supervise(const Frozen *cfg,int dir,int control_log,int worker_log,int cancel_fd) {
    Clock clock;
    long cap;
    uint64_t test;
    struct sigaction disposition;
    if (ctl.tr.slots || !cfg || dir<3 || cancel_fd<3 || control_log<3 || worker_log<3 ||
        control_log==worker_log || dir==control_log || dir==worker_log ||
        cancel_fd==dir || cancel_fd==control_log || cancel_fd==worker_log ||
        !continuous_init(&clock) ||
        !deadline(&clock,1,1000,&test) ||
        sigaction(SIGCHLD,NULL,&disposition) || disposition.sa_handler!=SIG_DFL ||
        (disposition.sa_flags&SA_NOCLDWAIT) ||
        !init_lanes(cfg,clock,control_log,worker_log)) return 1;
    Loop *c=&ctl;
    c->cancel=cancel_fd;
    storage.directory=dir;
    c->endpoint=tick(&c->tr);
    if (!endpoints(&storage.request,&c->request,397,&c->cap) ||
        !endpoints(&c->reply,&storage.reply,98,&storage.cap) ||
        !endpoints(&c->gate_read,&c->gate,1,&cap) ||
        fpathconf(c->cancel,_PC_PIPE_BUF)<57 ||
        !configure_io(c,&storage) ||
        !configure_spawn(c)) return 1;
    pthread_t thread;
    if (pthread_create(&thread,NULL,storage_loop,&storage)) return 1;
    // No join. On failure the caller must exit this single-attempt process.
    return execute(c)?0:1;
}
#else
static Slot harness_slots[HARNESS];
static Trace harness_trace;
static void block(const void *p,size_t n) {
    uint8_t length[4];
    be(length,n,4);
    assert(fwrite(length,1,4,stdout)==4);
    if (n) assert(fwrite(p,1,n,stdout)==n);
}
static void dump(void) {
    Trace *a=&ctl.tr,*b=&storage.tr;
    block(a->slots,a->count*256);
    block(b->slots,b->count*256);
    block(harness_slots,harness_trace.count*256);
    block(&a->accepted,ctl.cancellation.used==57?57:0);
    block(&visible,visible.bytes[0]?395:0);
    for (unsigned i=0;i<3;i++) {
        block(a->requests+i,i<a->nreq?397:0);
        block(b->requests+i,i<b->nreq?397:0);
        block(b->replies+i,i<b->nrep?98:0);
        block(a->replies+i,i<a->nrep?98:0);
    }
}
static void check_limits(const Frozen *f,Clock clock) {
    Trace t;
    assert(setup_trace(&t,control_slots,CONTROL,1,f,clock,-1));
    for (unsigned i=0;i<PAIRS;i++) {
        emit(&t,23,100);
        emit(&t,24,100);
    }
    for (unsigned i=0;i<OTHER;i++) emit(&t,2,100);
    assert(!t.failed && t.count==14510);
    emit(&t,1,100);
    assert(t.failed && t.count==14510);
    for (unsigned i=1;i<=3;i++) {
        unsigned size=i==1?CONTROL:i==2?WORKER:HARNESS;
        Slot *slots=i==1?control_slots:i==2?worker_slots:harness_slots;
        assert(setup_trace(&t,slots,size,i,f,clock,-1));
        for (unsigned j=0;j<size;j++) emit(&t,i==1?24:28,100);
        assert(!t.failed && t.count==size);
        Slot saved=slots[0];
        emit(&t,28,101);
        assert(t.failed && t.count==size && !memcmp(&saved,slots,sizeof saved));
    }
}
int main(int argc,char **argv) {
    assert(argc==6);
    sim.name=argv[1];
    sim.worker=sim.now=100;
    sim.blocked=atoi(argv[5])!=0;
    Frozen f={.fixture={44},.supervisor={55},.kind=atoi(argv[2]),
              .site=atoi(argv[3]),.delay=atoi(argv[4])};
    if (sim.name[0]=='E' || sim.name[0]=='F') {
        f.site=sim.name[0]=='E'?5:6;
        f.delay=atoi(sim.name+1);
    }
    get(&f.bindings,240);
    assert(getchar()==EOF);
    memset(f.operations[0],12,16);
    memset(f.operations[1],13,16);
    Clock clock;
    assert(clock_init(&clock,125,3));
    if (scenario("normal")) check_limits(&f,clock);
    Frozen invalid=f;
    memset(invalid.fixture,0,32);
    assert(!init_lanes(&invalid,clock,-1,-1));
    invalid=f;
    memcpy(invalid.operations[0],invalid.operations[1],16);
    assert(!init_lanes(&invalid,clock,-1,-1));
    assert(init_lanes(&f,clock,-1,-1));
    assert(setup_trace(&harness_trace,harness_slots,HARNESS,3,&f,clock,-1));
    emit(&harness_trace,29,100);
    ctl.request=4; ctl.reply=5; ctl.cancel=6; ctl.gate=7;
    ctl.endpoint=sim.now;
    storage.directory=8;
    storage.reply=9;
    assert(configure_io(&ctl,&storage) && sim.nonblocking_reply);
    assert(c519_cancel(&sim.ingress,&f.bindings) && enroll(&storage));
    if (scenario("refusal")) failure=1;
    bool ok=execute(&ctl);
    if (scenario("changedAtReap")) {
        assert(!ok && sim.signals==1 && !ctl.absent && ctl.custody);
        return 0;
    }
    if (scenario("changedCHLD") || scenario("autoReap") || scenario("competingWaiter") ||
        scenario("changedAfterProbe")) {
        assert(!ok && sim.spawns==1 && !sim.signals && !ctl.absent);
        assert(sim.waits==(scenario("changedAfterProbe")?1:0));
        return 0;
    }
    assert(sim.signals<=1 && sim.starts<=1 && sim.spawns<=1);
    if (scenario("normal")) assert(ok && sim.starts && sim.signals && sim.flushes==2);
    if (scenario("pending") || scenario("refusal") || scenario("late") ||
        scenario("expiry")) assert(!ok && !sim.spawns);
    if (scenario("swapBeforeStop")) assert(!ok && !sim.signals && !ctl.absent);
    if (scenario("badIdentity") || scenario("zeroIdentity") || scenario("swapIdentity")) assert(!ok && !sim.starts && !sim.signals && !ctl.absent);
    if (scenario("lateEOF")) assert(!ok);
    if (scenario("exactEOF")) assert(ok);
    if (scenario("badWall") || scenario("badSetup") || scenario("cancelAtWall") ||
        scenario("cancelAtSetup")) assert(!ok && sim.signals==1);
    if (scenario("fatalTick")) assert(!ok && ctl.late && !sim.starts);
    if (scenario("prepTick") || scenario("preSpawnTick")) {
        assert(!ok && !sim.spawns && !ctl.tr.failed && sim.flushes==2);
        unsigned found=0;
        for (unsigned i=0;i<ctl.tr.count;i++) {
            uint8_t *p=control_slots[i].v;
            if (p[7]==19) {
                assert(p[23]==ctl.action+1 && p[31]==ctl.action);
                found++;
            }
        }
        assert(found==1);
    }
    if (scenario("badAfterWall")) assert(!ok && ctl.action==ctl.wall);
    if (scenario("applyTie") || scenario("startTie")) assert(!ok);
    if (scenario("cancelPartialEOF") || scenario("replyPartialEOF")) assert(!ok);
    if (scenario("shutdownHung")) assert(!ok && sim.closed && sim.polls<=2010);
    if (scenario("replyAgain") || scenario("replyPipe") || scenario("replyShort") ||
        scenario("replyZero") || scenario("workerPartialEOF") || scenario("workerExcess"))
        assert(!ok && !sim.starts && sim.signals==1 && ctl.state.active);
    if (scenario("splitReply") || scenario("splitCancel") || scenario("splitWorker"))
        assert(ok && sim.starts && sim.signals==1);
    if (!strncmp(sim.name,"split",5)) assert(sim.fragments>0);
    if (scenario("replyAgain") || scenario("replyPipe") || scenario("replyShort") ||
        scenario("replyZero")) assert(sim.write_calls==2);
    if (scenario("identityFail") || scenario("terminalFail")) assert(!ok);
    if (scenario("prepPartial") || scenario("prepError") || scenario("cancelPrepLate") ||
        scenario("staleSpawn")) assert(!ok && !sim.spawns);
    if (scenario("regress") || scenario("excess") || scenario("controlOverflow"))
        assert(!ok && !sim.starts);
    if (scenario("alarm") || scenario("echild")) assert(!ok && !sim.signals);
    if (scenario("wake")) assert(ok && ctl.interruptions==1);
    if (scenario("replyEOF")) assert(!ok && ctl.reply<0 && sim.signals==1);
    if (scenario("cancelError")) assert(!ok && ctl.cancel<0 && sim.signals==1);
    if (scenario("controlOverflow")) assert(ctl.tr.failed && sim.signals==1);
    if (scenario("lateReady")) assert(ok && !sim.starts);
    if (scenario("cancelFinal")) assert(ok && !sim.starts);
    if (scenario("storm")) assert(!ok && ctl.interruptions==513);
    if (scenario("stuck")) assert(!ok && ctl.absent && sim.hung);
    if (scenario("budget") || scenario("budgetOver")) {
        assert(sim.waits==PAIRS && ctl.tr.count==14510);
        assert(ctl.tr.failed==scenario("budgetOver"));
        assert(ctl.tr.other==OTHER+scenario("budgetOver"));
    }
    if (scenario("capacity")) assert(!ok && sim.waits==PAIRS);
    if (scenario("tie") || scenario("stuck")) assert(!sim.starts && sim.signals==1);
    if (scenario("mixed")) control_slots[0].v[35]^=1;
    dump();
#ifdef C519_AUDIT_TEST
    uint8_t observations[28]={ctl.guard_checks,ctl.reply_eof,ctl.signalled,ctl.absent};
    be(observations+4,ctl.endpoint,8);
    be(observations+12,ctl.shutdown_tick,8);
    be(observations+20,ctl.eof_tick,8);
    block(observations,sizeof observations);
#endif
    return 0;
}
#endif
