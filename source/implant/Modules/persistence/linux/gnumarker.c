#include <stdio.h>
#include "gnumarker.h"
#define SAVE_FILE "save.txt"
int marker = 0;
void save_me(void)
{
    FILE *fp = fopen(SAVE_FILE, "w");
    if (fp == NULL) {
        printf("save error!\n");
        return;
    }

    fprintf(fp, "%d\n", marker);
    fclose(fp);
    printf("Game saved (%s).\n", SAVE_FILE);
}

void load_me(void)
{
    FILE *fp = fopen(SAVE_FILE, "r");
    if (fp == NULL) {
        return;
    }

    int saved_marker;
    if (fscanf(fp, "%d", &saved_marker) == 1) {
        marker = saved_marker;
    }

    fclose(fp);
}
int saved_marker()
{
    marker = marker + 1;
    return marker;

}