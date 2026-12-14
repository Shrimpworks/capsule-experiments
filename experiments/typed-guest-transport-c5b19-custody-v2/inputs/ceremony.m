#include "peer.h"

// The simulated console accepts exactly one bounded lowercase transcription.
bool ceremony(const char *text,size_t n,uint8_t *out,size_t size) {
    if (!text || !out || !size || size>8192 || n!=size*2) return false;
    for (size_t i=0;i<n;i++) {
        unsigned c=(unsigned char)text[i];
        if (c>='0' && c<='9') c-='0';
        else if (c>='a' && c<='f') c=c-'a'+10;
        else return false;
        out[i/2]=(uint8_t)((i%2?out[i/2]*16:0)+c);
    }
    return true;
}
