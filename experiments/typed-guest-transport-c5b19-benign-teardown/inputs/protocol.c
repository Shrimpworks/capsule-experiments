#include "bridge.h"
#include <CommonCrypto/CommonDigest.h>
#include <limits.h>
#include <pthread.h>
#include <string.h>
#include <unistd.h>

_Static_assert(sizeof(Request)==397 && sizeof(Reply)==98 &&
               sizeof(Record)==395 && sizeof(Cancel)==57 && sizeof(Bindings)==240,
               "C519 byte packing");

static const uint8_t policy[24] = {[6]=3,[7]=232,[14]=3,[15]=232,[22]=4,[23]=176};
static const uint8_t request_header[] = {'C','5','1','9',1,1,1,141};
static bool zero(const uint8_t *p, size_t n) {
    for (size_t i=0; i<n; i++) if (p[i]) return false;
    return true;
}
static void put64(uint8_t *dst, uint64_t n) {
    for (int i=7; i>=0; i--, n>>=8) dst[i]=(uint8_t)n;
}
static bool bindings_ok(const Bindings *b) {
    static const int offsets[2][5]={{0,80,96,112,224},{16,48,128,160,192}};
    if (!b) return false;
    for (int g=0; g<2; g++) {
        size_t n=g ? 32 : 16;
        for (int i=0; i<5; i++) {
            const uint8_t *v=b->bytes+offsets[g][i];
            if (zero(v,n)) return false;
            for (int j=0; j<i; j++)
                if (!memcmp(v,b->bytes+offsets[g][j],n)) return false;
        }
    }
    return true;
}
bool c519_identity(uint8_t dst[32], const uint8_t attempt[16], uint32_t pid,
                   uint64_t sequence, uint64_t tick, const uint8_t fixture[32]) {
    static const char domain[]="capsule.c5b19.process-identity/v1";
    uint8_t raw[sizeof domain+68];
    if (!dst || !attempt || !fixture || zero(attempt,16) || zero(fixture,32) ||
        !sequence || !tick || !pid || pid>INT32_MAX) return false;
    memcpy(raw,domain,sizeof domain);
    uint8_t *p=raw+sizeof domain;
    memcpy(p,attempt,16);
    for (int i=0; i<4; i++) p[16+i]=(uint8_t)(pid>>(24-8*i));
    put64(p+20,sequence);
    put64(p+28,tick);
    memcpy(p+36,fixture,32);
    return CC_SHA256(raw,sizeof raw,dst)!=NULL;
}

static bool fields_ok(const Bindings *b, const Fields *f) {
    if (!bindings_ok(b) || !f || !f->generation ||
        f->generation>UINT64_C(9007199254740991) || zero(f->operation,16) ||
        ((f->kind==1)!=(!memcmp(f->operation,b->bytes+224,16)))) return false;
    const uint8_t *p=f->candidate;
    if (p[0]!=1 || p[1]>1 || (p[1]==0)!=zero(p+2,32)) return false;
    switch (f->kind) {
    case 1: return zero(p+1,67);
    case 2: return p[1] && zero(p+34,34);
    case 3: return p[66]==1 && (p[67]==1 || p[67]==2) && !zero(p+34,32) &&
                   (!p[1] || !memcmp(p+2,p+34,32));
    default: return false;
    }
}
bool c519_request(Request *out, const Bindings *b, const Fields *f) {
    if (!out || !fields_ok(b,f)) return false;
    uint8_t pre[295]="capsule.c5b19.obligation/v1";
    pre[29]=1;
    memcpy(pre+30,b,240);
    memcpy(pre+270,policy,24);
    pre[294]=7;
    uint8_t *p=out->bytes;
    memcpy(p,request_header,8);
    memcpy(p+8,b,240);
    if (!CC_SHA256(pre,sizeof pre,p+248)) return false;
    memcpy(p+280,f->operation,16);
    put64(p+296,f->generation);
    p[304]=f->kind;
    memcpy(p+305,f->candidate,68);
    memcpy(p+373,policy,24);
    return true;
}
bool c519_decode(Request *out, const Bindings *b, const uint8_t *raw, size_t n) {
    if (!out || !raw || n!=397) return false;
    Fields f={.kind=raw[304]};
    memcpy(f.operation,raw+280,16);
    for (int i=296; i<304; i++) f.generation=(f.generation<<8)|raw[i];
    memcpy(f.candidate,raw+305,68);
    Request expected;
    if (!c519_request(&expected,b,&f) || memcmp(&expected,raw,n)) return false;
    *out=expected;
    return true;
}
bool c519_record(Record *out, const Bindings *b, const Request *req) {
    Request copy;
    if (!out || !req || !c519_decode(&copy,b,req->bytes,397)) return false;
    uint8_t *p=out->bytes;
    memcpy(p,"C5R1\0\1",6);
    memcpy(p+6,copy.bytes+8,272);
    memcpy(p+278,policy,24);
    memcpy(p+302,copy.bytes+296,8);
    memcpy(p+310,copy.bytes+280,16);
    memcpy(p+326,copy.bytes+304,69);
    return true;
}
bool c519_reply(Reply *out, const Bindings *b, const Request *req, uint8_t outcome) {
    Record rec;
    if (!out || outcome<1 || outcome>3 || !c519_record(&rec,b,req)) return false;
    uint8_t *p=out->bytes;
    memcpy(p,"C519\1\2\0\142",8);
    memcpy(p+8,req->bytes+280,25);
    if (!CC_SHA256(req->bytes+8,389,p+33)) return false;
    p[65]=outcome;
    memset(p+66,0,32);
    return outcome!=1 || CC_SHA256(&rec,sizeof rec,p+66)!=NULL;
}
bool c519_cancel(Cancel *out, const Bindings *b) {
    if (!out || !bindings_ok(b)) return false;
    memcpy(out,"C5CN\1\1\0\071",8);
    memcpy(out->bytes+8,b->bytes+80,48);
    out->bytes[56]=1;
    return true;
}
bool c519_cancel_once(Control *c, const uint8_t *raw, size_t n) {
    Cancel a;
    if (!c || c->cancelled || !raw || n!=57 || !c519_cancel(&a,&c->frozen) ||
        memcmp(raw,&a,n)) return false;
    c->cancelled=true;
    return true;
}
bool c519_begin(Control *c, const uint8_t *raw, size_t n) {
    Request r;
    if (!c || c->active || c->closed || !c519_decode(&r,&c->frozen,raw,n)) return false;
    const uint8_t *p=r.bytes;
    uint8_t k=p[304], generation[8];
    put64(generation,c->generation+1);
    if (memcmp(p+296,generation,8) || !memcmp(c->operation,p+280,16) ||
        (c->last==0)!=(k==1) || k<=c->last) return false;
    if (k==3 && (p[306]!=c->confirmed ||
        (c->last==2 && memcmp(p+339,c->runner,32)))) return false;
    c->pending=r;
    c->active=true;
    return true;
}
bool c519_expire_preparation(Control *c) {
    if (!c || c->closed || !c->active || c->pending.bytes[304]!=1) return false;
    c->closed=true;
    return true;
}
bool c519_settle(Control *c, const uint8_t *raw, size_t n) {
    Reply expected;
    if (!c || !c->active || !raw || n!=98 ||
        !c519_reply(&expected,&c->frozen,&c->pending,raw[65]) ||
        memcmp(&expected,raw,n)) return false;
    const uint8_t *p=c->pending.bytes;
    c->last=p[304];
    c->generation++;
    memcpy(c->operation,p+280,16);
    if (c->last==2) {
        memcpy(c->runner,p+307,32);
        c->confirmed=raw[65]==1;
    }
    c->closed=c->closed || c->last==3 || (c->last==1 && raw[65]!=1);
    c->active=false;
    return true;
}
static bool frame_size(size_t n) { return n==397 || n==98 || n==57; }
bool c519_feed(Reader *r, size_t goal, const uint8_t *p, size_t n) {
    if (!r || r->failed) return false;
    if (!p || !frame_size(goal) || !n || r->used>=goal || n>goal-r->used ||
        (r->used && r->goal!=goal)) {
        r->failed=true;
        return false;
    }
    r->goal=goal;
    memcpy(r->bytes+r->used,p,n);
    r->used+=n;
    return true;
}
bool c519_write(WriteOnce writer, int fd, long cap, const uint8_t *p, size_t n) {
    return writer && fd>=0 && frame_size(n) && cap>0 && (size_t)cap>=n &&
           p && writer(fd,p,n)==(ssize_t)n;
}

// One binding per process lifetime. The caller is the sole storage thread.
// No access from control, no join path, no reset or second admission.
#include <errno.h>
#include <stdio.h>
#include <fcntl.h>
#include <sys/file.h>
#include <sys/stat.h>
#include <time.h>
static pthread_mutex_t enrollment=PTHREAD_MUTEX_INITIALIZER;
static _Thread_local struct {
    bool bound, busy, ended, fired, fault;
    int dir;
    Bindings bindings;
    Request current;
    uint8_t kind, site;
    unsigned delay;
    Observe observe;
} lane;

bool c519_bind(int fd, const Bindings *b, uint8_t kind, uint8_t site,
               unsigned delay, Observe observe) {
    if (fd<0 || !bindings_ok(b) || !observe ||
        !((kind==0 && site==0 && delay==0) ||
          ((kind==2 || kind==3) && site>=1 && site<=4 &&
           (delay==0 || delay==800 || delay==1200 || delay==1600)))) return false;
    if (pthread_mutex_trylock(&enrollment)!=0) return false;
    lane.bound=true;
    lane.dir=fd;
    lane.bindings=*b;
    lane.kind=kind;
    lane.site=site;
    lane.delay=delay;
    lane.observe=observe;
    return true;
}
const Bindings *c519_context(void) {
    return lane.bound && lane.busy && !lane.ended ? &lane.bindings : NULL;
}
bool c519_worker(const uint8_t *raw, size_t n, Reply *out) {
    if (!lane.bound || lane.ended || lane.busy || !out) return false;
    lane.ended=true;
    *out=(Reply){0};
    if (!c519_decode(&lane.current,&lane.bindings,raw,n)) return false;
    lane.ended=false;
    lane.busy=true;
    Reply got, expected;
    int sent=BridgeApply(&lane.current,&got);
    lane.busy=false;
    lane.ended=true;
    if (sent!=1 || lane.fault ||
        !c519_reply(&expected,&lane.bindings,&lane.current,got.bytes[65]) ||
        memcmp(&got,&expected,sizeof got)) return false;
    *out=got;
    uint8_t k=lane.current.bytes[304];
    lane.ended=k==3 || (k==1 && got.bytes[65]!=1);
    return true;
}
int c519_edge(uint8_t kind, uint8_t site) {
    if (!c519_context() || lane.fired || kind!=lane.kind || site!=lane.site) return 0;
    lane.fired=true;
    if (!lane.observe(kind,site,lane.delay)) lane.fault=true;
#ifndef C519_CHECK
    if (lane.delay && !lane.fault) {
        struct timespec t={lane.delay/1000,(long)(lane.delay%1000)*1000000};
        if (nanosleep(&t,NULL)!=0) lane.fault=true;
    }
#endif
    return 1;
}

#ifndef C519_CHECK
// The harness owns the fresh directory. Borrow the same open directory
// descriptor for the entire attempt. Retain the owner lock until process exit.
static _Thread_local int owner=-1, temp=-1;
static bool absent(const char *leaf) {
    struct stat st;
    return fstatat(lane.dir,leaf,&st,AT_SYMLINK_NOFOLLOW)<0 && errno==ENOENT;
}
int c519_owner(void) {
    struct stat st;
    if (!c519_context() || owner!=-1 || fstat(lane.dir,&st)!=0 ||
        !S_ISDIR(st.st_mode) || (st.st_mode&07777)!=0700 || st.st_uid!=geteuid() ||
        fcntl(lane.dir,F_GETFD)!=FD_CLOEXEC) return 0;
    owner=openat(lane.dir,"owner",O_CREAT|O_EXCL|O_CLOEXEC|O_NOFOLLOW|O_RDWR,0600);
    return owner>=0 && flock(owner,LOCK_EX|LOCK_NB)==0 &&
           absent("record") && absent("candidate");
}
int c519_create(void) {
    if (!c519_context() || owner<0 || temp!=-1 || lane.fault) return 0;
    temp=openat(lane.dir,"candidate",O_WRONLY|O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC,0600);
    return temp>=0;
}
int c519_put(const uint8_t *record) {
    return c519_context() && temp>=0 && record && write(temp,record,395)==395;
}
int c519_sync(void) { return c519_context() && temp>=0 && fsync(temp)==0; }
int c519_close(void) {
    if (!c519_context() || temp<0) return 0;
    int fd=temp;
    temp=-1;
    return close(fd)==0;
}
int c519_rename(void) {
    return c519_context() && renameat(lane.dir,"candidate",lane.dir,"record")==0;
}
int c519_syncdir(void) {
    return c519_context() && !lane.fault && fsync(lane.dir)==0;
}
#endif

#ifdef C519_CHECK
// Linked test only. No live directory, transport, delay or process effects.
#ifdef NDEBUG
#error "C519_CHECK requires assertions"
#endif
#include <assert.h>
#include <stdlib.h>
static Request req[3];
static Record rec[3], visible, staged;
static Reply answers[3][3];
static Cancel cancel;
static unsigned elapsed, edges, calls, writes, syncs;
static int failure;
static ssize_t returned;
static bool observe(uint8_t k, uint8_t site, unsigned ms) {
    assert(k==lane.current.bytes[304] && site==lane.site && !edges);
    if (site==1) assert(writes==k-1u);
    if (site==2) assert(writes==k && syncs==k-1u);
    if (site>=3) assert(syncs==k);
    edges++;
    elapsed+=ms;
    return true;
}
int c519_owner(void) { return failure!=1; }
int c519_create(void) { return failure!=2; }
int c519_put(const uint8_t *p) {
    assert(writes<3 && !memcmp(p,&rec[writes],395));
    memcpy(&staged,p,395);
    writes++;
    return failure!=3;
}
int c519_sync(void) { return failure!=4; }
int c519_close(void) { return failure!=5; }
int c519_rename(void) {
    if (failure==6) return 0;
    visible=staged;
    return 1;
}
int c519_syncdir(void) { syncs++; return failure!=7; }
static ssize_t one(int fd,const void *p,size_t n) {
    assert(fd==7 && p && n<=397);
    calls++;
    return returned;
}
static void get(void *p,size_t n) { assert(fread(p,1,n,stdin)==n); }
static void check_io(const uint8_t *raw, size_t n) {
    Reader a={0};
    assert(c519_feed(&a,n,raw,1) && c519_feed(&a,n,raw+1,n-1));
    assert(!memcmp(raw,a.bytes,n) && !c519_feed(&a,n,raw,1));
    Reader truncated={0};
    assert(c519_feed(&truncated,n,raw,n-1) && !c519_feed(&truncated,n,raw,0));
    Reader excess={0};
    assert(!c519_feed(&excess,n,raw,n+1));
    calls=0;
    assert(!c519_write(one,7,n-1,raw,n) && !calls);
    for (returned=-1; returned<=(ssize_t)n+1; returned++) {
        calls=0;
        assert(c519_write(one,7,512,raw,n)==(returned==(ssize_t)n));
        assert(calls==1);
    }
}
static void check_codec(Bindings b) {
    Control c={.frozen=b};
    uint8_t attempt[16],fixture[32],id[32];
    memset(attempt,1,16);
    memset(fixture,4,32);
    const uint8_t known[32]={0x13,0xeb,0x9b,0xa7,0xe7,0x6f,0xa3,0xcb,0x91,0x42,0xe1,0x97,0xcd,0x57,0x0d,0x1d,0xd9,0xd1,0xab,0xe2,0x97,0xcc,0x40,0xdf,0xf2,0x41,0x0f,0xde,0x77,0x00,0xb2,0x9c};
    assert(c519_identity(id,attempt,42,7,9,fixture) && !memcmp(id,known,32));
    assert(!c519_identity(id,attempt,0,7,9,fixture));
    // A pending preparation can expire. Consume a late result without
    // reopening the history or substituting another operation.
    for (int i=0;i<3;i++) {
        Control late={.frozen=b};
        assert(c519_begin(&late,req[0].bytes,397));
        assert(!c519_begin(&late,req[1].bytes,397));
        assert(c519_expire_preparation(&late));
        assert(c519_settle(&late,answers[0][i].bytes,98));
        assert(late.closed && !c519_begin(&late,req[1].bytes,397));
    }
    check_io(cancel.bytes,57);
    check_io(req[0].bytes,397);
    check_io(answers[0][0].bytes,98);
    for (int j=0;j<57;j++) {
        Cancel bad=cancel;
        bad.bytes[j]^=1;
        assert(!c519_cancel_once(&c,bad.bytes,57));
    }
    assert(!c519_cancel_once(&c,cancel.bytes,56) && !c519_cancel_once(&c,cancel.bytes,58));
    assert(c519_cancel_once(&c,cancel.bytes,57) && !c519_cancel_once(&c,cancel.bytes,57));
    for (int i=0;i<3;i++) {
        Request r=req[i];
        Record actual;
        assert(c519_record(&actual,&b,&r) && !memcmp(&actual,&rec[i],395));
        for (int k=1;k<=3;k++) {
            Reply reply;
            assert(c519_reply(&reply,&b,&r,k) && !memcmp(&reply,&answers[i][k-1],98));
        }
        assert(!c519_begin(&c,r.bytes,396) && !c519_begin(&c,r.bytes,398));
        for (int j=0;j<397;j++) {
            Request bad=r;
            bad.bytes[j]^=1;
            Control test=c;
            // Only a fresh post-preparation ID or the first publication
            // of a different nonzero runner is independently well-formed.
            bool alternative=(i>0 && j>=280 && j<296) ||
                             (i==1 && j>=307 && j<339);
            bool accepted=c519_begin(&test,bad.bytes,397);
            assert(accepted==alternative);
            if (alternative) {
                assert(!c519_settle(&test,answers[i][0].bytes,98));
                assert(test.active);
            } else {
                assert(!test.active && test.generation==c.generation);
            }
        }
        if (i>0) {
            Request duplicate=r;
            memcpy(duplicate.bytes+280,c.operation,16);
            assert(!c519_begin(&c,duplicate.bytes,397));
        }
        if (i==2) {
            Request changed=r;
            changed.bytes[307]^=1;
            changed.bytes[339]^=1;
            assert(!c519_begin(&c,changed.bytes,397));
            changed=r;
            memset(changed.bytes+306,0,33);
            assert(!c519_begin(&c,changed.bytes,397));
        }
        assert(c519_begin(&c,r.bytes,397) && !c519_begin(&c,r.bytes,397));
        assert(!c519_settle(&c,answers[i][0].bytes,97) && !c519_settle(&c,answers[i][0].bytes,99));
        for (int j=0;j<98;j++) {
            Reply bad=answers[i][0];
            bad.bytes[j]^=1;
            assert(!c519_settle(&c,bad.bytes,98));
        }
        assert(c519_settle(&c,answers[i][0].bytes,98) && !c519_settle(&c,answers[i][0].bytes,98));
    }
}
int main(int argc,char **argv) {
    assert(argc==5);
    int k=atoi(argv[1]),site=atoi(argv[2]),ms=atoi(argv[3]);
    failure=atoi(argv[4]);
    for (int i=0;i<3;i++) {
        get(&req[i],397);
        get(&rec[i],395);
        get(&answers[i],294);
    }
    get(&cancel,57);
    assert(getchar()==EOF);
    Bindings b;
    memcpy(&b,req[0].bytes+8,240);
    check_codec(b);
    assert(!c519_bind(7,&b,2,1,799,observe));
    assert(c519_bind(7,&b,k,site,ms,observe) && !c519_bind(7,&b,k,site,ms,observe));
    Control c={.frozen=b};
    for (int i=0;i<3;i++) {
        Reply a;
        assert(c519_begin(&c,req[i].bytes,397));
        bool sent=c519_worker(c.pending.bytes,397,&a);
        assert(c.active && !c519_begin(&c,req[i].bytes,397));
        if (failure) {
            assert(sent && !memcmp(&a,&answers[0][failure==7?2:1],98));
            assert((!memcmp(&visible,&rec[0],395))==(failure==7));
            assert(c519_settle(&c,a.bytes,98) && c.closed);
            break;
        }
        assert(!memcmp(&visible,&rec[i],395));
        if (i+1==k && site==4) {
            assert(!sent && c.active && !c519_worker(req[2].bytes,397,&a));
            break;
        }
        assert(sent && !memcmp(&a,&answers[i][0],98));
        assert(c519_settle(&c,a.bytes,98));
    }
    assert(edges==(unsigned)(site!=0) && elapsed==(unsigned)ms);
    return 0;
}
#endif
