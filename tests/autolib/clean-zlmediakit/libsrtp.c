#include <srtp2/srtp.h>

int main(void) {
    return srtp_init() != srtp_err_status_ok;
}
