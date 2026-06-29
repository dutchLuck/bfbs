#include <stdlib.h>
#include <mpfr.h>

#include <stdio.h>

mpfr_t* mpfr_create(long prec) {
    mpfr_t* p = (mpfr_t*)malloc(sizeof(mpfr_t));
    if (p) {
        mpfr_init2(*p, (mpfr_prec_t)prec);
    } else {
        /* allocation failed */
    }
    return p;
}

void mpfr_destroy(mpfr_t* p) {
    if (p) {
        mpfr_clear(*p);
        free(p);
    }
}

int mpfr_set_str_c(mpfr_t* p, const char* s, int base, int rnd) {
    return mpfr_set_str(*p, s, base, rnd);
}

int mpfr_snprintf_c(char* buf, size_t n, const char* fmt, mpfr_t* p) {
    return mpfr_snprintf(buf, n, fmt, *p);
}

void mpfr_set_c(mpfr_t* z, mpfr_t* x, int rnd) {
    mpfr_set(*z, *x, rnd);
}

void mpfr_add_c(mpfr_t* z, mpfr_t* x, mpfr_t* y, int rnd) {
    mpfr_add(*z, *x, *y, rnd);
}

void mpfr_sub_c(mpfr_t* z, mpfr_t* x, mpfr_t* y, int rnd) {
    mpfr_sub(*z, *x, *y, rnd);
}

void mpfr_mul_c(mpfr_t* z, mpfr_t* x, mpfr_t* y, int rnd) {
    mpfr_mul(*z, *x, *y, rnd);
}

void mpfr_div_c(mpfr_t* z, mpfr_t* x, mpfr_t* y, int rnd) {
    mpfr_div(*z, *x, *y, rnd);
}

void mpfr_sqrt_c(mpfr_t* z, mpfr_t* x, int rnd) {
    mpfr_sqrt(*z, *x, rnd);
}

int mpfr_cmp_c(mpfr_t* x, mpfr_t* y) {
    return mpfr_cmp(*x, *y);
}
