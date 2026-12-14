// Offline candidate. Gate 3 closes both entry points independently of caller input.
#define _DARWIN_C_SOURCE
#include "clock.h"
#include "protocol.h"
#include <assert.h>
#include <errno.h>
#include <dirent.h>

// Keep sanitizer findings, including raw PCs, for offline symbolization.
// A diagnostic must not ask an external helper to resolve names.
#if defined(C519_INSTRUMENTED)
__attribute__((no_sanitize("address","undefined"),visibility("default"),used))
const char *__asan_default_options(void) { return "symbolize=0"; }
__attribute__((no_sanitize("address","undefined"),visibility("default"),used))
const char *__ubsan_default_options(void) { return "symbolize=0"; }
#endif

#include <fcntl.h>
#include <signal.h>
#include <spawn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <unistd.h>
#include <CommonCrypto/CommonDigest.h>

typedef struct { unsigned kind,site,ms; bool cancel; } Case;
static bool select_case(const char *id, Case *out) {
    *out=(Case){0};
    if (!strcmp(id,"normal")) return true;
    if (!strcmp(id,"cancel")) return out->cancel=true;
    const unsigned delays[]={0,800,1200,1600};
    for (unsigned s=1;s<=6;s++) for (unsigned i=0;i<4;i++) {
        for (unsigned k=s<=4?2:0;k<=(s<=4?3:0);k++) {
            char name[24];
            snprintf(name,sizeof name,"%u-%c-%u",k,'A'+s-1,delays[i]);
            if (!strcmp(name,id)) {
                *out=(Case){k,s,delays[i],false};
                return true;
            }
        }
    }
    return false;
}

// Only the four images and detached receipt belong in a fresh deployment.
// The attempt directory changes name only after custody has ended.
static bool exact_names(const char *path,const char *const *names,unsigned count) {
    DIR *d=opendir(path);
    if (!d) return false;
    unsigned seen=0;
    bool ok=false;
    for (unsigned i=0;i<=count+2;i++) {
        errno=0;
        struct dirent *e=readdir(d);
        if (!e) { ok=!errno && seen==((1U<<count)-1); break; }
        if (!strcmp(e->d_name,".") || !strcmp(e->d_name,"..")) continue;
        unsigned j=0;
        while (j<count && strcmp(e->d_name,names[j])) j++;
        if (j==count || (seen&(1U<<j))) break;
        seen|=1U<<j;
    }
    return !closedir(d) && ok;
}
static bool deployment_names(const char *phase) {
    const char *names[]={"fixture","supervisor","harness","oracle","gate4.approval",phase};
    return exact_names(".",names,phase?6:5);
}
static bool initial_files(void) {
    const char *names[]={"control","worker","harness","inventory"};
    return exact_names("attempt",names,4);
}

#ifndef C519_SUPERVISOR
typedef struct { pid_t created; bool attempted; } Custody;
static bool watchdog(Custody *c,pid_t observed,int elapsed7,pid_t waited,bool exclusive) {
    if (c->attempted || observed<=0 || c->created!=observed || (elapsed7!=0 && elapsed7!=1) ||
        waited!=0 || !exclusive) return false;
    c->attempted=true;
    return true;
}
#endif

#ifndef C519_TEST
#include "bindings.h"
#endif
#ifdef C519_SUPERVISOR
static bool fixture_unchanged(void);
#include "supervisor.c"
#endif

#ifdef C519_TEST
// No files or deployment receipts created. Substitute only OS observations.
static int admission_fault;
static uint8_t decision_bytes[32];
static int mock_open(const char *name,int flags) {
    if (!strcmp(name,".")) return 3;
    assert((flags&O_NOFOLLOW) && (flags&O_CLOEXEC));
    if (!strcmp(name,"gate4.approval")) return admission_fault==1?-1:5;
    return 4;
}
static int mock_stat(int fd,struct stat *s) {
    *s=(struct stat){.st_uid=geteuid(),.st_nlink=1,.st_ino=7,.st_dev=1,
        .st_flags=UF_IMMUTABLE,.st_size=fd==5?32:1};
    s->st_mode=fd==3?S_IFDIR|0700:fd==4?S_IFREG|0500:S_IFREG|0400;
    if (fd==3 && admission_fault==2) s->st_ino++;
    if (fd==3 && admission_fault==3) s->st_mode|=0020;
    if (fd==5 && admission_fault==4) s->st_flags=0;
    if (fd==5 && admission_fault==5) s->st_mode|=0200;
    if (fd==4 && admission_fault==9) s->st_flags=0;
    return 0;
}
static int mock_lookup(const char *name,struct stat *s) {
    assert(name);
    mock_stat(4,s);
    if (admission_fault==6) s->st_ino++;
    return 0;
}
static ssize_t mock_read(int fd,void *buf,size_t len) {
    uint8_t *b=buf;
    if (fd==4) {assert(len==1);b[0]=admission_fault==7;return 1;}
    assert(fd==5 && len==33);
    memcpy(b,decision_bytes,32);
    if (admission_fault==8) b[0]++;
    return 32;
}
#define open mock_open
static unsigned closed_fds;
static int mock_close(int fd) {assert(fd>=3 && fd<32);closed_fds|=1U<<fd;return 0;}
#define close mock_close
#define fstat mock_stat
#define lstat mock_lookup
#define read mock_read
#define getcwd(path,size) strcpy(path,"/synthetic")
#endif
static bool private_dir(int fd,struct stat *s) {
    return fd>=3 && !fstat(fd,s) && S_ISDIR(s->st_mode) &&
           s->st_uid==geteuid() && (s->st_mode&07777)==0700;
}
static bool same(const struct stat *a,const struct stat *b) {
    return a->st_dev==b->st_dev && a->st_ino==b->st_ino;
}
static bool image(const char *name,uint8_t digest[32],struct stat *s) {
    int fd=open(name,O_RDONLY|O_NOFOLLOW|O_CLOEXEC|O_NONBLOCK);
    if (fd<3 || fstat(fd,s) || !S_ISREG(s->st_mode) || s->st_nlink!=1 ||
        s->st_uid!=geteuid() || (s->st_mode&07777)!=0500 || !(s->st_flags&UF_IMMUTABLE) ||
        s->st_size<=0 || s->st_size>67108864) return false;
    uint8_t *bytes=malloc(s->st_size);
    struct stat after;
    bool ok=bytes && read(fd,bytes,s->st_size)==s->st_size &&
            CC_SHA256(bytes,(CC_LONG)s->st_size,digest) &&
            !lstat(name,&after) && same(s,&after) && after.st_size==s->st_size &&
            after.st_mode==s->st_mode && after.st_flags==s->st_flags;
    free(bytes);
    return !close(fd) && ok;
}
typedef struct {
    char path[1024];
    struct stat root,files[4];
    uint8_t digest[4][32];
} Inventory;
// Only an out-of-band owner decision can supply a deployment digest.
static bool inventory_digest(Inventory *inv,const char *id,uint8_t digest[32]) {
    if (strlen(id)>16 || strlen(inv->path)>1023) return false;
    char packet[2048];
    int n=snprintf(packet,sizeof packet,"C519/v1\n%s\n%s\n%llu %llu\n",id,inv->path,
        (unsigned long long)inv->root.st_dev,(unsigned long long)inv->root.st_ino);
    for (int i=0;i<4;i++) {
        if (n<0 || n>1700) return false;
        int m=snprintf(packet+n,sizeof packet-n,"%llu %llu\n",
            (unsigned long long)inv->files[i].st_dev,(unsigned long long)inv->files[i].st_ino);
        if (m<0 || m>=100) return false;
        n+=m;
        memcpy(packet+n,inv->digest[i],32);
        n+=32;
    }

    return CC_SHA256(packet,n,digest)!=NULL;
}
static bool matches(Inventory *inv,const char *id,char **env,const uint8_t *decision,size_t size) {
    uint8_t digest[32];
    return decision && size==32 && !*env && inventory_digest(inv,id,digest) &&
           !memcmp(decision,digest,32);
}
#ifndef C519_TEST
#include <sys/sysctl.h>
static bool host_matches(void) {
    char build[64]={0},version[64]={0},arch[64]={0};
    size_t b=sizeof build,v=sizeof version,a=sizeof arch;
    struct stat st;
    // Exclude a sibling library ahead of the pinned toolchain runtime.
    return lstat("libclang_rt.asan_osx_dynamic.dylib",&st)<0 && errno==ENOENT &&
        !sysctlbyname("kern.osversion",build,&b,NULL,0) && b==sizeof "25G83" &&
        !memcmp(build,"25G83",b) &&
        !sysctlbyname("kern.osproductversion",version,&v,NULL,0) && v==sizeof "26.6.2" &&
        !memcmp(version,"26.6.2",v) &&
        !sysctlbyname("hw.machine",arch,&a,NULL,0) && a==sizeof "arm64" &&
        !memcmp(arch,"arm64",a);
}
#else
static bool host_matches(void) { return admission_fault!=10; }
#endif
static bool root_unchanged(const Inventory *inv) {
#ifdef C519_TEST
    return inv->path[0] && admission_fault!=11;
#else
    struct stat held,named;
    char current[sizeof inv->path];
    return getcwd(current,sizeof current) && !strcmp(current,inv->path) &&
        !stat(".",&held) && same(&held,&inv->root) &&
        !lstat(inv->path,&named) && same(&held,&named) &&
        S_ISDIR(named.st_mode) && named.st_uid==geteuid() &&
        (named.st_mode&07777)==0700;
#endif
}
static bool inspect_receipt(Inventory *inv,const char *id,char **env) {
    if (!host_matches()) return false;
    const char *names[]={"fixture","supervisor","harness","oracle"};
    int root=open(".",O_DIRECTORY|O_CLOEXEC);
    if (!private_dir(root,&inv->root) || close(root) || !getcwd(inv->path,sizeof inv->path) ||
        strchr(inv->path,'\n')) return false;
    for (int i=0;i<4;i++)
        if (!image(names[i],inv->digest[i],&inv->files[i])) return false;
    // Detached receipt, only meaningful under the independently established
    // exclusive-owner premise. No receipt is provisioned by this experiment.
    int auth=open("gate4.approval",O_RDONLY|O_CLOEXEC|O_NOFOLLOW|O_NONBLOCK);
    struct stat s;
    uint8_t receipt[33];
    if (auth<3 || fstat(auth,&s) || s.st_uid!=geteuid() || s.st_nlink!=1 ||
        !S_ISREG(s.st_mode) || (s.st_mode&07777)!=0400 || !(s.st_flags&UF_IMMUTABLE) ||
        s.st_size!=32 || read(auth,receipt,sizeof receipt)!=32 || close(auth)) return false;
    return root_unchanged(inv) && matches(inv,id,env,receipt,32);
}
#if defined(C519_SUPERVISOR) || defined(C519_TEST)
static bool valid_channels(const struct stat actual[3],const struct stat names[2],const int flags[3]) {
    for (int i=0;i<2;i++) {
        const struct stat *s=&actual[i];
        if (!same(s,&names[i]) || !S_ISREG(s->st_mode) ||
            s->st_uid!=geteuid() || (s->st_mode&07777)!=0600 ||
            s->st_nlink!=1 || s->st_size!=0 || flags[i]<0 ||
            (flags[i]&(O_ACCMODE|O_APPEND))!=O_WRONLY) return false;
    }
    return !same(&actual[0],&actual[1]) && S_ISFIFO(actual[2].st_mode) &&
        flags[2]>=0 && (flags[2]&O_ACCMODE)==O_RDONLY;
}
#endif
#ifndef C519_TEST
#include <mach-o/dyld.h>
static bool self_path_matches(const Inventory *inv) {
    char path[1024];
    uint32_t size=sizeof path;
    struct stat s;
#ifdef C519_SUPERVISOR
    unsigned index=1;
#else
    unsigned index=2;
#endif
    return !_NSGetExecutablePath(path,&size) && !lstat(path,&s) &&
           S_ISREG(s.st_mode) && same(&s,&inv->files[index]);
}
#endif
static bool attest(Inventory *inv,const char *id,char **env) {
    // Keep native launch closed even if a caller fabricates a local receipt.
    const bool gate4_released=false;
    if (!inspect_receipt(inv,id,env)) return false;
#ifndef C519_TEST
    if (!self_path_matches(inv)) return false;
#endif
    return gate4_released;
}
#ifndef C519_TEST
static bool unchanged(const Inventory *inv,const char *name,unsigned index) {
    uint8_t hash[32];
    struct stat s;
    return host_matches() && root_unchanged(inv) &&
        image(name,hash,&s) && same(&s,&inv->files[index]) &&
        !memcmp(hash,inv->digest[index],32) && root_unchanged(inv);
}
#ifdef C519_SUPERVISOR
static const Inventory *deployment;
static bool fixture_unchanged(void) {
    return deployment && deployment_names("attempt") && unchanged(deployment,"fixture",0);
}
// Local post-custody observations only. No fields enter the frozen transport.
static bool save_supervision(const struct stat *attempt) {
    if (ctl.custody || !ctl.absent) return false;
    uint8_t raw[48]={0};
    be(raw,getpid(),4);
    be(raw+4,(uint32_t)attempt->st_dev,8);
    be(raw+12,attempt->st_ino,8);
    raw[20]=ctl.guard_checks;
    raw[21]=ctl.reply_eof;
    raw[22]=ctl.signalled;
    raw[23]=ctl.absent;
    be(raw+24,ctl.endpoint,8);
    be(raw+32,ctl.shutdown_tick,8);
    be(raw+40,ctl.eof_tick,8);
    int fd=openat(3,"supervision",O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC|O_WRONLY,0600);
    return fd>=0 && write(fd,raw,sizeof raw)==sizeof raw && !fsync(fd) && !close(fd);
}
int main(int argc,char **argv,char **env) {
    Case test;
    Inventory inv;
    struct stat a,b;
    if (argc!=2 || !select_case(argv[1],&test) || !attest(&inv,argv[1],env) ||
        !deployment_names("attempt") || !initial_files() || !private_dir(3,&a) || lstat("attempt",&b) || !same(&a,&b)) return 1;
    for (int fd=3;fd<=6;fd++) if (fcntl(fd,F_SETFD,FD_CLOEXEC)) return 1;
    struct stat actual[3],names[2];
    int flags[3];
    for (int i=0;i<3;i++) {
        if (fstat(4+i,&actual[i])) return 1;
        flags[i]=fcntl(4+i,F_GETFL);
    }
    if (fstatat(3,"control",names,AT_SYMLINK_NOFOLLOW) ||
        fstatat(3,"worker",names+1,AT_SYMLINK_NOFOLLOW) ||
        !valid_channels(actual,names,flags)) return 1;
    Frozen f={.bindings=fixed,.kind=test.kind,.site=test.site,.delay=test.ms};
    memcpy(f.fixture,inv.digest[0],32);
    memcpy(f.supervisor,inv.digest[1],32);
    memset(f.operations[0],12,16);
    memset(f.operations[1],13,16);
    deployment=&inv;
    int result=c519_supervise(&f,3,4,5,6);
    if (!save_supervision(&a)) result=1;
    _exit(result);
}
#else
static bool exclusive(void) {
    struct sigaction sa;
    return !sigaction(SIGCHLD,NULL,&sa) && sa.sa_handler==SIG_DFL &&
           !(sa.sa_flags&SA_NOCLDWAIT);
}
static int create_file(int dir,const char *name) {
    return openat(dir,name,O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC|O_WRONLY,0600);
}

#endif
#endif
#ifndef C519_SUPERVISOR
#ifdef C519_TEST
static int polls,kills,writes,mode;
static pid_t simulated_wait(pid_t child,int *status,int opts) {
    assert(opts==WNOHANG && child==2);
    polls++;
    if (polls==1) { errno=EINTR;return -1; }
    *status=0;
    return mode!=2 && polls>=3?child:0;
}
static int simulated_action(pid_t p,int sig) {assert(p==2 && sig==SIGKILL);kills++;return 0;}
#define waitpid simulated_wait
#define kill simulated_action
#define continuous_tick() ((mode==1?500000001ULL:9000000001ULL)+polls)
#define exclusive() true
#define usleep(x) 0
static const Bindings fixed={0};
static ssize_t simulate_write(int fd,const uint8_t *p,size_t n) {
    assert(fd==3 && n==57 && !memcmp(p,"C5CN\1\1\0\071",8) && p[56]==1 && polls==2);
    writes++;
    return n;
}
#define write simulate_write
#endif
#ifdef C519_TEST
static int ambient=-1,replacement_flags,replacement_set;
static int entry_flags(int fd) {
    if ((fd<3 && fd!=ambient) || (fd>=3 && fd==ambient)) return 0;
    errno=EBADF;
    return -1;
}
#else
static int entry_flags(int fd) { return fcntl(fd,F_GETFD); }
#endif
static bool entry_descriptors(void) {
#ifdef C519_TEST
    int limit=64;
#else
    int limit=getdtablesize();
#endif
    if (limit<3 || limit>1048576) return false;
    for (int i=0;i<limit;i++) {
        int flags=entry_flags(i);
        if (i<3 ? flags!=0 : (flags!=-1 || errno!=EBADF)) return false;
    }
    return true;
}
// Darwin SETEXEC replaces this image. CLOEXEC_DEFAULT excludes even
// sparse high descriptors beyond the entry scan and later runtime opens.
// An error never falls back to another process or a less restricted exec.
static bool replace_with_verifier(int dir,char **args) {
    const short flags=POSIX_SPAWN_SETEXEC|POSIX_SPAWN_CLOEXEC_DEFAULT;
    if (dir<3) return false;
#ifdef C519_TEST
    (void)args;
    replacement_flags=flags;
    replacement_set=1;
#else
    posix_spawnattr_t attrs;
    posix_spawn_file_actions_t allow;
    if (posix_spawnattr_init(&attrs) || posix_spawnattr_setflags(&attrs,flags) ||
        posix_spawn_file_actions_init(&allow) ||
        posix_spawn_file_actions_adddup2(&allow,dir,STDIN_FILENO)) return false;
#endif
    for (int fd=1;fd<=2;fd++) {
#ifdef C519_TEST
        replacement_set|=1<<fd;
#else
        if (posix_spawn_file_actions_addopen(&allow,fd,"/dev/null",O_WRONLY,0)) return false;
#endif
    }
#ifndef C519_TEST
    char *empty[]={NULL};
    (void)posix_spawn(NULL,"./oracle",&allow,&attrs,args,empty);
#endif
    return false;
}
static void number(uint8_t *p,uint64_t n,int width) {
    while (width) { p[--width]=n; n>>=8; }
}
// Raw direct-child observations. Never interpreted as fixture evidence.
static uint8_t custody[64];
// Retire only a successful, snapshotted attempt. Keep the same directory
// inode for the read-only verifier, with no recursive deletion or overwrite.
static bool ready_to_retire(bool clean,bool reaped,bool snapshot,bool same_dir,bool vacant) {
    return clean && reaped && snapshot && same_dir && vacant;
}
#ifndef C519_TEST
static bool retire_attempt(int dir,const struct stat *run,const Inventory *inv) {
    struct stat st,cur;
    uint8_t record[396],digest[32];
    int fd=openat(dir,"record",O_RDONLY|O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC);
    if (fd<3 || fstat(fd,&st) || !S_ISREG(st.st_mode) || st.st_uid!=geteuid() ||
        st.st_nlink!=1 || (st.st_mode&07777)!=0600 || st.st_size!=395 ||
        read(fd,record,sizeof record)!=395 || close(fd)) return false;
    if (!CC_SHA256(record,395,digest)) return false;
    fd=create_file(dir,"record.digest");
    if (fd<3 || write(fd,digest,32)!=32 || fsync(fd) || close(fd)) return false;
    if (fstatat(dir,"candidate",&cur,AT_SYMLINK_NOFOLLOW)==0 || errno!=ENOENT ||
        fstatat(dir,"record",&cur,AT_SYMLINK_NOFOLLOW) || !same(&cur,&st)) return false;
    bool identity=root_unchanged(inv) && !lstat("attempt",&cur) && same(run,&cur);
    bool vacant=lstat("snapshot",&cur)<0 && errno==ENOENT;
    if (!ready_to_retire(custody[32]==0 && !memcmp(custody+32,(uint8_t[16]){0},16),
                         !memcmp(custody,custody+20,4) && !memcmp(custody+24,(uint8_t[8]){0},8),
                         true,identity,vacant)) return false;
    if (renameatx_np(AT_FDCWD,"attempt",AT_FDCWD,"snapshot",RENAME_EXCL)) return false;
    return !lstat("snapshot",&cur) && same(&cur,run) && root_unchanged(inv);
}
#endif
static bool release_sources(int copies[4],int reader) {
    bool ok=close(reader)==0;
    for (int i=0;i<4;i++) if (close(copies[i])) ok=false;
    return ok;
}
static bool reap(pid_t child, Clock *clock,uint64_t start,bool *contained,int writer,bool cancel) {
    Custody c={child,false};
    memset(custody,0,sizeof custody);
    number(custody,child,4);
    number(custody+4,start,8);
    bool delivery_failed=false;
    for (unsigned i=0;i<8500;i++) {
        int status;
        uint64_t now=continuous_tick();
        if (!sample_tick(clock,now) || !exclusive()) return false;
        pid_t w=waitpid(child,&status,WNOHANG);
        int error=w<0?errno:0;
        number(custody+12,now,8);
        number(custody+20,w,4);
        number(custody+24,error,4);
        number(custody+28,w==child?status:0,4);
        if (w<0 && error==EINTR) continue;
        if (w==child) {
            if (!exclusive()) return false;
            *contained=true;
#ifndef C519_TEST
            uint64_t observed=continuous_tick();
            if (!sample_tick(clock,observed)) return false;
            number(custody+12,observed,8);
#endif
            return !delivery_failed && !cancel && !c.attempted && WIFEXITED(status) && WEXITSTATUS(status)==0;
        }
        if (w!=0) return false;
        bool already=c.attempted;
        if (watchdog(&c,child,elapsed(clock,start,now,7000),w,exclusive())) {
            number(custody+32,now,8);
            int result=kill(child,SIGKILL);
            int err=result?errno:0;
            number(custody+40,result,4);
            number(custody+44,err,4);
            if (result) return false;
        }
        if (already && elapsed(clock,start,now,8000)>=0) return false;
        if (cancel && !c.attempted && elapsed(clock,start,now,500)>=0) {
            uint8_t frame[57]="C5CN\1\1\0\071";
            memcpy(frame+8,fixed.bytes+80,48);
            frame[56]=1;
            number(custody+48,now,8);
            ssize_t sent=write(writer,frame,57);
            number(custody+56,sent,4);
            if (sent!=57) delivery_failed=true;
            cancel=false;
        }
        if (usleep(1000) && errno!=EINTR) return false;
    }
    return false;
}
#ifdef C519_TEST
int main(void) {
    Case c;
    assert(deployment_names(NULL));
    assert(!deployment_names("attempt"));
    assert(!mkdir("attempt",0700) && deployment_names("attempt") && !deployment_names(NULL));
    assert(!initial_files());
    assert(!mkdir("fixture.asan",0700) && !deployment_names("attempt"));
    assert(select_case("normal",&c) && !c.cancel);
    assert(select_case("cancel",&c) && c.cancel);
    assert(select_case("3-D-1600",&c) && c.ms==1600 && c.kind==3 && c.site==4);
    assert(!select_case("2-E-0",&c) && !select_case("normal/",&c));
    Inventory inv={.path="/synthetic"};
    char *env[]={NULL},*dirty[]={"x",NULL};
    for (int i=0;i<32;i++)
        assert(ready_to_retire(i&1,i&2,i&4,i&8,i&16)==(i==31));
    assert(entry_descriptors());
    ambient=63;
    assert(!entry_descriptors());
    ambient=0;
    assert(!entry_descriptors());
    ambient=-1;
    assert(!replace_with_verifier(3,NULL));
    assert(replacement_flags==(POSIX_SPAWN_SETEXEC|POSIX_SPAWN_CLOEXEC_DEFAULT));
    assert(replacement_set==7);
    struct stat channels[3]={{0}},names[2]={{0}};
    int modes[3]={O_WRONLY,O_WRONLY,O_RDONLY};
    for (int i=0;i<2;i++) {
        channels[i].st_mode=S_IFREG|0600;
        channels[i].st_uid=geteuid();
        channels[i].st_ino=10+i;
        channels[i].st_nlink=1;
        names[i]=channels[i];
    }
    channels[2].st_mode=S_IFIFO;
    assert(valid_channels(channels,names,modes));
    for (int i=0;i<3;i++) {
        int saved=modes[i];
        modes[i]=O_RDWR;
        assert(!valid_channels(channels,names,modes));
        modes[i]=saved;
    }
    channels[2].st_mode=S_IFREG;
    assert(!valid_channels(channels,names,modes));
    channels[2].st_mode=S_IFIFO;
    names[0].st_ino++;
    assert(!valid_channels(channels,names,modes));
    channels[0]=channels[1];
    assert(!valid_channels(channels,names,modes));
    int copies[]={10,11,12,13};
    assert(release_sources(copies,7) && closed_fds==0x3c80);
    Inventory measured={0};
    assert(!inspect_receipt(&measured,"normal",env));
    assert(inventory_digest(&measured,"normal",decision_bytes));
    assert(inspect_receipt(&measured,"normal",env));
    assert(!attest(&measured,"normal",env));
    assert(!inspect_receipt(&measured,"normal",dirty));
    for (admission_fault=1;admission_fault<=11;admission_fault++) {
        assert(!inspect_receipt(&measured,"normal",env));
        assert(!attest(&measured,"normal",env));
    }
    uint8_t pin[32];
    assert(inventory_digest(&inv,"normal",pin));
    assert(matches(&inv,"normal",env,pin,32));
    assert(!matches(&inv,"normal",env,NULL,0));
    assert(!matches(&inv,"normal",dirty,pin,32));
    assert(!matches(&inv,"cancel",env,pin,32));
    for (int i=0;i<4;i++) {
        inv.digest[i][0]++;
        assert(!matches(&inv,"normal",env,pin,32));
        inv.digest[i][0]--;
    }
    inv.root.st_ino++;
    assert(!matches(&inv,"normal",env,pin,32));
    Clock clock;
    bool contained=false;
    assert(clock_init(&clock,1,1));
    assert(!reap(2,&clock,1,&contained,3,false) && contained && kills==1);
    assert(custody[23]==2 && custody[35]!=0);
    mode=1; polls=0; contained=false;
    assert(clock_init(&clock,1,1));
    assert(reap(2,&clock,1,&contained,3,true) && contained && writes==1 && kills==1);
    mode=2; polls=0; contained=false;
    assert(clock_init(&clock,1,1));
    assert(!reap(2,&clock,1,&contained,3,false) && !contained && kills==2);
    for (int p=-1;p<=3;p++) for (int w=-1;w<=3;w++)
        for (int t=-1;t<=2;t++) for (int x=0;x<2;x++) {
            Custody child={2,false};
            assert(watchdog(&child,p,t,w,x)==(p==2 && (t==0 || t==1) && !w && x));
            if (child.attempted) assert(!watchdog(&child,2,1,0,true));
        }
}

#else
int main(int argc,char **argv,char **env) {
    Inventory inv;
    Clock clock;
    Case test;
    if (argc!=2 || !entry_descriptors() || !select_case(argv[1],&test) ||
        !attest(&inv,argv[1],env) || !exclusive() || !continuous_init(&clock)) return 1;
    umask(077);
    struct stat prior;
    if (!deployment_names(NULL) || !lstat("snapshot",&prior) || errno!=ENOENT || mkdir("attempt",0700)) return 1;
    int dir=open("attempt",O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC);
    struct stat run,check;
    if (!private_dir(dir,&run) || lstat("attempt",&check) || !same(&run,&check)) return 1;
    int control=create_file(dir,"control"),worker=create_file(dir,"worker");
    int log=create_file(dir,"harness"),meta=create_file(dir,"inventory"),pipefd[2];
    if (control<3 || worker<3 || log<3 || meta<3 || pipe(pipefd) ||
        fcntl(pipefd[0],F_SETFD,FD_CLOEXEC) || fcntl(pipefd[1],F_SETFD,FD_CLOEXEC) ||
        fcntl(pipefd[1],F_SETNOSIGPIPE,1) ||
        dprintf(meta,"%s/attempt\n%llu %llu\n%s\n",inv.path,(unsigned long long)run.st_dev,
                (unsigned long long)run.st_ino,argv[1])<0) return 1;
    posix_spawnattr_t attr;
    posix_spawn_file_actions_t acts;
    if (posix_spawnattr_init(&attr) || posix_spawnattr_setflags(&attr,POSIX_SPAWN_CLOEXEC_DEFAULT) ||
        posix_spawn_file_actions_init(&acts)) return 1;
    for (int i=0;i<3;i++)
        if (posix_spawn_file_actions_addopen(&acts,i,"/dev/null",O_RDWR,0)) return 1;
    int source[]={dir,control,worker,pipefd[0]},copies[4];
    for (int i=0;i<4;i++) {
        int fd=copies[i]=fcntl(source[i],F_DUPFD_CLOEXEC,10);
        if (fd<10 || posix_spawn_file_actions_adddup2(&acts,fd,i+3)) return 1;
    }
    char *args[]={"supervisor",argv[1],NULL},*empty[]={NULL};
    pid_t child;
    if (!deployment_names("attempt") || !initial_files() || !unchanged(&inv,"supervisor",1) || !exclusive()) return 1;
    uint64_t before=continuous_tick();
    if (!before || posix_spawn(&child,"./supervisor",&acts,&attr,args,empty) || child<=0) return 1;
    uint64_t start=continuous_tick();
    bool ok=release_sources(copies,pipefd[0]),contained=false;
    if (!sample_tick(&clock,start)) ok=false;
    ok=reap(child,&clock,start,&contained,pipefd[1],test.cancel) && ok;
    if (close(pipefd[1])) ok=false;
    // Separate harness observation of the original directory and spawn window.
    uint8_t origin[24];
    number(origin,(uint32_t)run.st_dev,8);
    number(origin+8,run.st_ino,8);
    number(origin+16,before,8);
    int descriptor=create_file(dir,"origin");
    if (descriptor<0 || write(descriptor,origin,sizeof origin)!=sizeof origin ||
        fsync(descriptor) || close(descriptor)) ok=false;
    int report=create_file(dir,"custody");
    if (report<0 || write(report,custody,sizeof custody)!=sizeof custody ||
        fsync(report) || close(report)) ok=false;
    if (!contained) {
        dprintf(meta,"unresolved %d %llu manual cleanup required\n",child,(unsigned long long)start);
        fsync(meta);
        return 1;
    }
    int observed=create_file(dir,"observed");
    uint8_t evidence[81]={0};
    memcpy(evidence,argv[1],strlen(argv[1]));
    memcpy(evidence+16,inv.digest,64);
    evidence[80]=ok;
    if (observed<0 || write(observed,evidence,81)!=81 || close(observed)) ok=false;
    uint8_t slot[256]="C5EV\1\3\0\035";
    number(slot+8,1,8);
    number(slot+16,continuous_tick(),8);
    number(slot+32,clock.numer,4);
    number(slot+36,clock.denom,4);
    CC_SHA256(fixed.bytes,240,slot+40);
    if (write(log,slot,256)!=256 || close(log) ||
        dprintf(meta,"%d %llu %d\n",child,(unsigned long long)start,ok)<0 || close(meta)) ok=false;
    if (!deployment_names("attempt") || !unchanged(&inv,"oracle",3) || lstat("attempt",&check) || !same(&run,&check)) return 1;
    if (ok && !retire_attempt(dir,&run,&inv)) ok=false;
    if (!deployment_names(ok?"snapshot":"attempt") || !unchanged(&inv,"oracle",3)) return 1;
    char *verify[]={"oracle",argv[1],ok?"reaped":"manual",NULL};
    // Preserve only the original read-only directory handle as verifier stdin.
    (void)replace_with_verifier(dir,verify);
    return 1;
}
#endif
#endif
