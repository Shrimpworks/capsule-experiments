#include "envelope.h"
// Bounds before any signature work. Do not authorize from shape.
bool parse_pipe(const uint8_t *p,size_t n,bool verify) {
    const unsigned sizes[]={767,707,98,verify?106:0,805};
    const unsigned kinds[]={0,4,5,verify?7:6,8};
    if (!p || n>8192) return false;
    for (unsigned i=0;i<(verify?5u:4u);i++) {
        if (n<2) return false;
        unsigned len=256u*p[0]+p[1];
        p+=2;n-=2;
        if (!len || len>n || (i && p[0]!=kinds[i])) return false;
        if (sizes[i]) {
            if (len!=sizes[i]) return false;
        } else if (len<164 || len>4259 || 163u+256u*p[161]+p[162]!=len) return false;
        p+=len;n-=len;
    }
    return n==0;
}
