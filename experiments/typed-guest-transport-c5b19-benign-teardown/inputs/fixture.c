// Inert experiment fixture. Test builds replace every process effect.
#include <stdbool.h>
#include <signal.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <unistd.h>
#include <errno.h>

// Keep sanitizer findings, including raw PCs, for offline symbolization.
// A diagnostic must not ask an external helper to resolve names.
#if defined(C519_INSTRUMENTED)
__attribute__((no_sanitize("address","undefined"),visibility("default"),used))
const char *__asan_default_options(void) { return "symbolize=0"; }
__attribute__((no_sanitize("address","undefined"),visibility("default"),used))
const char *__ubsan_default_options(void) { return "symbolize=0"; }
#endif

#ifdef C519_TEST
#include <assert.h>
static int fault,armed,reads;
static int disposition(int sig,void *unused,struct sigaction *sa) {
    assert(sig==SIGALRM && !unused);
    sa->sa_handler=fault==1?SIG_IGN:SIG_DFL;
    return 0;
}
static int mask_read(int how,void *unused,sigset_t *set) {
    assert(how==SIG_BLOCK && !unused);
    sigemptyset(set);
    if (fault==2) sigaddset(set,SIGALRM);
    return 0;
}
static int inspect(int fd,struct stat *s) {
    s->st_mode=fd==3 && fault!=3?S_IFIFO:S_IFCHR;
    return 0;
}
static int flags(int fd,int op) {
    if (fd>=4 && !(fault==4 && fd==7)) {errno=EBADF;return -1;}
    if (op==F_GETFD) return fault==5?FD_CLOEXEC:0;
    return fd==3 && fault!=6?O_RDONLY:O_RDWR;
}
static int arm(unsigned seconds) {assert(!reads && seconds==4);armed++;return fault==7;}
static int gate(int fd,unsigned char *b,size_t size) {
    assert(fd==3 && size==1 && armed==1);
    reads++;
    *b=fault==8?'?':'G';
    return fault==9?0:1;
}
#define sigaction(...) disposition(__VA_ARGS__)
#define sigprocmask mask_read
#define fstat inspect
#define fcntl flags
#define getdtablesize() 8
#define alarm arm
#define read gate
#endif
static int enter(int argc,char **env) {
    struct sigaction sa;
    struct stat st;
    sigset_t mask;
    if (argc!=1 || *env || sigaction(SIGALRM,NULL,&sa) || sa.sa_handler!=SIG_DFL ||
        sigprocmask(SIG_BLOCK,NULL,&mask) || sigismember(&mask,SIGALRM)!=0 ||
        alarm(4)!=0) return 1;
    for (int i=0;i<4;i++) {
        if (fstat(i,&st) || fcntl(i,F_GETFD)!=0 ||
            (i==3 ? !S_ISFIFO(st.st_mode) : !S_ISCHR(st.st_mode)) ||
            (fcntl(i,F_GETFL)&O_ACCMODE)!=(i==3?O_RDONLY:O_RDWR)) return 1;
    }
    int limit=getdtablesize();
    if (limit<4 || limit>65536) return 1;
    for (int i=4;i<limit;i++) if (fcntl(i,F_GETFD)!=-1 || errno!=EBADF) return 1;
    unsigned char token;
    return read(3,&token,1)!=1 || token!='G';
}
#ifdef C519_TEST
int main(void) {
    for (fault=0;fault<=11;fault++) {
        armed=reads=0;
        char *env[]={fault==10?"x":NULL,NULL};
        assert(enter(fault==11?2:1,env)==(fault!=0));
        assert(reads==(fault==0 || fault==8 || fault==9));
    }
}
#else
int main(int argc,char **argv,char **env) {
    (void)argv;
    if (enter(argc,env)) return 1;
    for (;;) pause();
}
#endif
