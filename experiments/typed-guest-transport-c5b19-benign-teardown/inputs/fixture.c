// Gate 3. No path operations, environment inspection or output.
#include <stdbool.h>
#include <signal.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <unistd.h>

static bool admissible(int argc, bool disposition, bool unblocked, bool descriptors,
                       bool armed_before_read) {
    return argc == 1 && disposition && unblocked && descriptors && armed_before_read;
}
#ifdef C519_TEST
#include <assert.h>
int main(void) {
    for (int bits=0; bits<32; ++bits)
        assert(admissible(1+(bits&1), bits&2, bits&4, bits&8, bits&16)==(bits==30));
}
#else
int main(int argc, char **argv, char **env) {
    (void)argv;
    struct sigaction sa;
    struct stat st;
    sigset_t mask;
    if (*env || sigaction(SIGALRM,NULL,&sa) || sigprocmask(SIG_BLOCK,NULL,&mask))
        return 1;
    bool fds = true;
    for (int i=0;i<4;i++) {
        if (fstat(i,&st) || fcntl(i,F_GETFD)!=0 ||
            (i==3 ? !S_ISFIFO(st.st_mode) : !S_ISCHR(st.st_mode)) ||
            (fcntl(i,F_GETFL)&O_ACCMODE)!=(i==3?O_RDONLY:O_RDWR)) fds=false;
    }
    // The spawn allowlist
    // excludes higher descriptors, including sparse sets.
    int limit=getdtablesize();
    if (limit<4 || limit>65536) return 1;
    for (int i=4;i<limit;i++) if (fcntl(i,F_GETFD)!=-1) return 1;
    if (!admissible(argc,sa.sa_handler==SIG_DFL,sigismember(&mask,SIGALRM)==0,
                    fds,alarm(4)==0)) return 1;
    unsigned char token;
    if (read(3,&token,1)!=1 || token!='G') return 1;
    for (;;) pause();
}
#endif
