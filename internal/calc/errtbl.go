package calc

import (
	"fmt"
	"strings"
	"syscall"
)

// Error codes of calc computations.
const (
	E__NONE           = 0
	E__BASE           = 10000
	E__USERDEF        = 20000
	E__USERMAX        = 32767
	E__HIGHEST        = 10611
	NULL_ERRNUM       = -1
	INV_ERRNUM        = -2
	E_DIVBYZERO       = 10001
	E_ZERODIVZERO     = 10002
	E_ADD             = 10003
	E_SUB             = 10004
	E_MUL             = 10005
	E_DIV             = 10006
	E_NEG             = 10007
	E_SQUARE          = 10008
	E_INV             = 10009
	E_INCV            = 10010
	E_DECV            = 10011
	E_INT             = 10012
	E_FRAC            = 10013
	E_CONJ            = 10014
	E_APPR_1          = 10015
	E_APPR_2          = 10016
	E_APPR_3          = 10017
	E_ROUND_1         = 10018
	E_ROUND_2         = 10019
	E_ROUND_3         = 10020
	E_BROUND_1        = 10021
	E_BROUND_2        = 10022
	E_BROUND_3        = 10023
	E_SQRT_1          = 10024
	E_SQRT_2          = 10025
	E_SQRT_3          = 10026
	E_ROOT_1          = 10027
	E_ROOT_2          = 10028
	E_ROOT_3          = 10029
	E_NORM            = 10030
	E_SHIFT_1         = 10031
	E_SHIFT_2         = 10032
	E_SCALE_1         = 10033
	E_SCALE_2         = 10034
	E_POWI_1          = 10035
	E_POWI_2          = 10036
	E_POWER_1         = 10037
	E_POWER_2         = 10038
	E_POWER_3         = 10039
	E_QUO_1           = 10040
	E_QUO_2           = 10041
	E_QUO_3           = 10042
	E_MOD_1           = 10043
	E_MOD_2           = 10044
	E_MOD_3           = 10045
	E_SGN             = 10046
	E_ABS_1           = 10047
	E_ABS_2           = 10048
	E_EVAL            = 10049
	E_STR             = 10050
	E_EXP_1           = 10051
	E_EXP_2           = 10052
	E_FPUTC_1         = 10053
	E_FPUTC_2         = 10054
	E_FPUTC_3         = 10055
	E_FGETC_1         = 10056
	E_FGETC_2         = 10057
	E_FOPEN_1         = 10058
	E_FOPEN_2         = 10059
	E_FREOPEN_1       = 10060
	E_FREOPEN_2       = 10061
	E_FREOPEN_3       = 10062
	E_FCLOSE_1        = 10063
	E_FFLUSH          = 10064
	E_FPUTS_1         = 10065
	E_FPUTS_2         = 10066
	E_FPUTS_3         = 10067
	E_FGETS_1         = 10068
	E_FGETS_2         = 10069
	E_FPUTSTR_1       = 10070
	E_FPUTSTR_2       = 10071
	E_FPUTSTR_3       = 10072
	E_FGETSTR_1       = 10073
	E_FGETSTR_2       = 10074
	E_FGETLINE_1      = 10075
	E_FGETLINE_2      = 10076
	E_FGETFIELD_1     = 10077
	E_FGETFIELD_2     = 10078
	E_REWIND_1        = 10079
	E_FILES           = 10080
	E_PRINTF_1        = 10081
	E_PRINTF_2        = 10082
	E_FPRINTF_1       = 10083
	E_FPRINTF_2       = 10084
	E_FPRINTF_3       = 10085
	E_STRPRINTF_1     = 10086
	E_STRPRINTF_2     = 10087
	E_FSCAN_1         = 10088
	E_FSCAN_2         = 10089
	E_STRSCAN         = 10090
	E_FSCANF_1        = 10091
	E_FSCANF_2        = 10092
	E_FSCANF_3        = 10093
	E_FSCANF_4        = 10094
	E_STRSCANF_1      = 10095
	E_STRSCANF_2      = 10096
	E_STRSCANF_3      = 10097
	E_STRSCANF_4      = 10098
	E_SCANF_1         = 10099
	E_SCANF_2         = 10100
	E_SCANF_3         = 10101
	E_FTELL_1         = 10102
	E_FTELL_2         = 10103
	E_FSEEK_1         = 10104
	E_FSEEK_2         = 10105
	E_FSEEK_3         = 10106
	E_FSIZE_1         = 10107
	E_FSIZE_2         = 10108
	E_FEOF_1          = 10109
	E_FEOF_2          = 10110
	E_FERROR_1        = 10111
	E_FERROR_2        = 10112
	E_UNGETC_1        = 10113
	E_UNGETC_2        = 10114
	E_UNGETC_3        = 10115
	E_BIGEXP          = 10116
	E_ISATTY_1        = 10117
	E_ISATTY_2        = 10118
	E_ACCESS_1        = 10119
	E_ACCESS_2        = 10120
	E_SEARCH_1        = 10121
	E_SEARCH_2        = 10122
	E_SEARCH_3        = 10123
	E_SEARCH_4        = 10124
	E_SEARCH_5        = 10125
	E_SEARCH_6        = 10126
	E_RSEARCH_1       = 10127
	E_RSEARCH_2       = 10128
	E_RSEARCH_3       = 10129
	E_RSEARCH_4       = 10130
	E_RSEARCH_5       = 10131
	E_RSEARCH_6       = 10132
	E_MANYOPEN        = 10133
	E_REWIND_2        = 10134
	E_STRERROR_1      = 10135
	E_STRERROR_2      = 10136
	E_COS_1           = 10137
	E_COS_2           = 10138
	E_SIN_1           = 10139
	E_SIN_2           = 10140
	E_EVAL_2          = 10141
	E_ARG_1           = 10142
	E_ARG_2           = 10143
	E_POLAR_1         = 10144
	E_POLAR_2         = 10145
	E_FCNT            = 10146
	E_MATFILL_1       = 10147
	E_MATFILL_2       = 10148
	E_MATDIM          = 10149
	E_MATSUM          = 10150
	E_ISIDENT         = 10151
	E_MATTRANS_1      = 10152
	E_MATTRANS_2      = 10153
	E_DET_1           = 10154
	E_DET_2           = 10155
	E_DET_3           = 10156
	E_MATMIN_1        = 10157
	E_MATMIN_2        = 10158
	E_MATMIN_3        = 10159
	E_MATMAX_1        = 10160
	E_MATMAX_2        = 10161
	E_MATMAX_3        = 10162
	E_CP_1            = 10163
	E_CP_2            = 10164
	E_CP_3            = 10165
	E_DP_1            = 10166
	E_DP_2            = 10167
	E_DP_3            = 10168
	E_STRLEN          = 10169
	E_STRCAT          = 10170
	E_SUBSTR_1        = 10171
	E_SUBSTR_2        = 10172
	E_CHAR            = 10173
	E_ORD             = 10174
	E_INSERT_1        = 10175
	E_INSERT_2        = 10176
	E_PUSH            = 10177
	E_APPEND          = 10178
	E_DELETE_1        = 10179
	E_DELETE_2        = 10180
	E_POP             = 10181
	E_REMOVE          = 10182
	E_LN_1            = 10183
	E_LN_2            = 10184
	E_ERROR_1         = 10185
	E_ERROR_2         = 10186
	E_EVAL_3          = 10187
	E_EVAL_4          = 10188
	E_RM_1            = 10189
	E_RM_2            = 10190
	E_RDPERM          = 10191
	E_WRPERM          = 10192
	E_EXPERM          = 10193
	E_MIN             = 10194
	E_MAX             = 10195
	E_LISTMIN         = 10196
	E_LISTMAX         = 10197
	E_SIZE            = 10198
	E_NO_C_ARG        = 10199
	E_NO_CUSTOM       = 10200
	E_UNK_CUSTOM      = 10201
	E_BLK_1           = 10202
	E_BLK_2           = 10203
	E_BLK_3           = 10204
	E_BLK_4           = 10205
	E_BLKFREE_1       = 10206
	E_BLKFREE_2       = 10207
	E_BLKFREE_3       = 10208
	E_BLKFREE_4       = 10209
	E_BLKFREE_5       = 10210
	E_BLOCKS_1        = 10211
	E_BLOCKS_2        = 10212
	E_COPY_01         = 10213
	E_COPY_02         = 10214
	E_COPY_03         = 10215
	E_COPY_04         = 10216
	E_COPY_05         = 10217
	E_COPY_06         = 10218
	E_COPY_07         = 10219
	E_COPY_08         = 10220
	E_COPY_09         = 10221
	E_COPY_10         = 10222
	E_COPY_11         = 10223
	E_COPY_12         = 10224
	E_COPY_13         = 10225
	E_COPY_14         = 10226
	E_COPY_15         = 10227
	E_COPY_16         = 10228
	E_COPY_17         = 10229
	E_COPYF_1         = 10230
	E_COPYF_2         = 10231
	E_COPYF_3         = 10232
	E_COPYF_4         = 10233
	E_PROTECT_1       = 10234
	E_PROTECT_2       = 10235
	E_PROTECT_3       = 10236
	E_MATFILL_3       = 10237
	E_MATFILL_4       = 10238
	E_MATTRACE_1      = 10239
	E_MATTRACE_2      = 10240
	E_MATTRACE_3      = 10241
	E_TAN_1           = 10242
	E_TAN_2           = 10243
	E_COT_1           = 10244
	E_COT_2           = 10245
	E_SEC_1           = 10246
	E_SEC_2           = 10247
	E_CSC_1           = 10248
	E_CSC_2           = 10249
	E_SINH_1          = 10250
	E_SINH_2          = 10251
	E_COSH_1          = 10252
	E_COSH_2          = 10253
	E_TANH_1          = 10254
	E_TANH_2          = 10255
	E_COTH_1          = 10256
	E_COTH_2          = 10257
	E_SECH_1          = 10258
	E_SECH_2          = 10259
	E_CSCH_1          = 10260
	E_CSCH_2          = 10261
	E_ASIN_1          = 10262
	E_ASIN_2          = 10263
	E_ACOS_1          = 10264
	E_ACOS_2          = 10265
	E_ATAN_1          = 10266
	E_ATAN_2          = 10267
	E_ACOT_1          = 10268
	E_ACOT_2          = 10269
	E_ASEC_1          = 10270
	E_ASEC_2          = 10271
	E_ACSC_1          = 10272
	E_ACSC_2          = 10273
	E_ASINH_1         = 10274
	E_ASINH_2         = 10275
	E_ACOSH_1         = 10276
	E_ACOSH_2         = 10277
	E_ATANH_1         = 10278
	E_ATANH_2         = 10279
	E_ACOTH_1         = 10280
	E_ACOTH_2         = 10281
	E_ASECH_1         = 10282
	E_ASECH_2         = 10283
	E_ACSCH_1         = 10284
	E_ACSCH_2         = 10285
	E_GD_1            = 10286
	E_GD_2            = 10287
	E_AGD_1           = 10288
	E_AGD_2           = 10289
	E_LOGINF          = 10290
	E_STRADD          = 10291
	E_STRMUL          = 10292
	E_STRNEG          = 10293
	E_STRSUB          = 10294
	E_BIT_1           = 10295
	E_BIT_2           = 10296
	E_SETBIT_1        = 10297
	E_SETBIT_2        = 10298
	E_SETBIT_3        = 10299
	E_OR              = 10300
	E_AND             = 10301
	E_STROR           = 10302
	E_STRAND          = 10303
	E_XOR             = 10304
	E_COMP            = 10305
	E_STRDIFF         = 10306
	E_STRCOMP         = 10307
	E_SEG_1           = 10308
	E_SEG_2           = 10309
	E_SEG_3           = 10310
	E_STRSEG          = 10311
	E_HIGHBIT_1       = 10312
	E_HIGHBIT_2       = 10313
	E_LOWBIT_1        = 10314
	E_LOWBIT_2        = 10315
	E_CONTENT         = 10316
	E_HASHOP          = 10317
	E_HEAD_1          = 10318
	E_HEAD_2          = 10319
	E_STRHEAD         = 10320
	E_TAIL_1          = 10321
	E_TAIL_2          = 10322
	E_STRTAIL         = 10323
	E_STRSHIFT        = 10324
	E_STRCMP          = 10325
	E_STRNCMP         = 10326
	E_XOR_1           = 10327
	E_XOR_2           = 10328
	E_STRCPY          = 10329
	E_STRNCPY         = 10330
	E_BACKSLASH       = 10331
	E_SETMINUS        = 10332
	E_INDICES_1       = 10333
	E_INDICES_2       = 10334
	E_EXP_3           = 10335
	E_SINH_3          = 10336
	E_COSH_3          = 10337
	E_SIN_3           = 10338
	E_COS_3           = 10339
	E_GD_3            = 10340
	E_AGD_3           = 10341
	E_POWER_4         = 10342
	E_ROOT_4          = 10343
	E_DGT_1           = 10344
	E_DGT_2           = 10345
	E_DGT_3           = 10346
	E_PLCS_1          = 10347
	E_PLCS_2          = 10348
	E_DGTS_1          = 10349
	E_DGTS_2          = 10350
	E_ILOG            = 10351
	E_ILOGB           = 10352
	E_IBASE10_LOG     = 10353
	E_IBASE2_LOG      = 10354
	E_COMB_1          = 10355
	E_COMB_2          = 10356
	E_CTLN            = 10357
	E_BERN            = 10358
	E_EULER           = 10359
	E_SLEEP           = 10360
	E_TTY             = 10361
	E_ASSIGN_1        = 10362
	E_ASSIGN_2        = 10363
	E_ASSIGN_3        = 10364
	E_ASSIGN_4        = 10365
	E_ASSIGN_5        = 10366
	E_ASSIGN_6        = 10367
	E_ASSIGN_7        = 10368
	E_ASSIGN_8        = 10369
	E_ASSIGN_9        = 10370
	E_SWAP_1          = 10371
	E_SWAP_2          = 10372
	E_SWAP_3          = 10373
	E_QUOMOD_1        = 10374
	E_QUOMOD_2        = 10375
	E_QUOMOD_3        = 10376
	E_PREINC_1        = 10377
	E_PREINC_2        = 10378
	E_PREINC_3        = 10379
	E_PREDEC_1        = 10380
	E_PREDEC_2        = 10381
	E_PREDEC_3        = 10382
	E_POSTINC_1       = 10383
	E_POSTINC_2       = 10384
	E_POSTINC_3       = 10385
	E_POSTDEC_1       = 10386
	E_POSTDEC_2       = 10387
	E_POSTDEC_3       = 10388
	E_INIT_01         = 10389
	E_INIT_02         = 10390
	E_INIT_03         = 10391
	E_INIT_04         = 10392
	E_INIT_05         = 10393
	E_INIT_06         = 10394
	E_INIT_07         = 10395
	E_INIT_08         = 10396
	E_INIT_09         = 10397
	E_INIT_10         = 10398
	E_LIST_1          = 10399
	E_LIST_2          = 10400
	E_LIST_3          = 10401
	E_LIST_4          = 10402
	E_LIST_5          = 10403
	E_LIST_6          = 10404
	E_MODIFY_1        = 10405
	E_MODIFY_2        = 10406
	E_MODIFY_3        = 10407
	E_MODIFY_4        = 10408
	E_MODIFY_5        = 10409
	E_FPATHOPEN_1     = 10410
	E_FPATHOPEN_2     = 10411
	E_LOG_1           = 10412
	E_LOG_2           = 10413
	E_LOG_3           = 10414
	E_FGETFILE_1      = 10415
	E_FGETFILE_2      = 10416
	E_FGETFILE_3      = 10417
	E_ESTR            = 10418
	E_STRCASECMP      = 10419
	E_STRNCASECMP     = 10420
	E_ISUPPER         = 10421
	E_ISLOWER         = 10422
	E_ISALNUM         = 10423
	E_ISALPHA         = 10424
	E_ISASCII         = 10425
	E_ISCNTRL         = 10426
	E_ISDIGIT         = 10427
	E_ISGRAPH         = 10428
	E_ISPRINT         = 10429
	E_ISPUNCT         = 10430
	E_ISSPACE         = 10431
	E_ISXDIGIT        = 10432
	E_STRTOUPPER      = 10433
	E_STRTOLOWER      = 10434
	E_TAN_3           = 10435
	E_TAN_4           = 10436
	E_COT_3           = 10437
	E_COT_4           = 10438
	E_SEC_3           = 10439
	E_CSC_3           = 10440
	E_TANH_3          = 10441
	E_TANH_4          = 10442
	E_COTH_3          = 10443
	E_COTH_4          = 10444
	E_SECH_3          = 10445
	E_CSCH_3          = 10446
	E_ASIN_3          = 10447
	E_ACOS_3          = 10448
	E_ASINH_3         = 10449
	E_ACOSH_3         = 10450
	E_ATAN_3          = 10451
	E_ACOT_3          = 10452
	E_ASEC_3          = 10453
	E_ACSC_3          = 10454
	E_ATANH_3         = 10455
	E_ACOTH_3         = 10456
	E_ASECH_3         = 10457
	E_ACSCH_3         = 10458
	E_D2R_1           = 10459
	E_D2R_2           = 10460
	E_R2D_1           = 10461
	E_R2D_2           = 10462
	E_G2R_1           = 10463
	E_G2R_2           = 10464
	E_R2G_1           = 10465
	E_R2G_2           = 10466
	E_D2G_1           = 10467
	E_G2D_1           = 10468
	E_D2DMS_1         = 10469
	E_D2DMS_2         = 10470
	E_D2DMS_3         = 10471
	E_D2DMS_4         = 10472
	E_D2DM_1          = 10473
	E_D2DM_2          = 10474
	E_D2DM_3          = 10475
	E_D2DM_4          = 10476
	E_G2GMS_1         = 10477
	E_G2GMS_2         = 10478
	E_G2GMS_3         = 10479
	E_G2GMS_4         = 10480
	E_G2GM_1          = 10481
	E_G2GM_2          = 10482
	E_G2GM_3          = 10483
	E_G2GM_4          = 10484
	E_H2HMS_1         = 10485
	E_H2HMS_2         = 10486
	E_H2HMS_3         = 10487
	E_H2HMS_4         = 10488
	E_H2HM_1          = 10489
	E_H2HM_2          = 10490
	E_H2HM_3          = 10491
	E_H2HM_4          = 10492
	E_DMS2D_1         = 10493
	E_DMS2D_2         = 10494
	E_DM2D_1          = 10495
	E_DM2D_2          = 10496
	E_GMS2G_1         = 10497
	E_GMS2G_2         = 10498
	E_GM2G_1          = 10499
	E_GM2G_2          = 10500
	E_HMS2H_1         = 10501
	E_HMS2H_2         = 10502
	E_HM2H_1          = 10503
	E_HM2H_2          = 10504
	E_LOG2_1          = 10505
	E_LOG2_2          = 10506
	E_LOG2_3          = 10507
	E_LOGN_1          = 10508
	E_LOGN_2          = 10509
	E_LOGN_3          = 10510
	E_LOGN_4          = 10511
	E_LOGN_5          = 10512
	E_VERSIN_1        = 10513
	E_VERSIN_2        = 10514
	E_VERSIN_3        = 10515
	E_AVERSIN_1       = 10516
	E_AVERSIN_2       = 10517
	E_AVERSIN_3       = 10518
	E_COVERSIN_1      = 10519
	E_COVERSIN_2      = 10520
	E_COVERSIN_3      = 10521
	E_ACOVERSIN_1     = 10522
	E_ACOVERSIN_2     = 10523
	E_ACOVERSIN_3     = 10524
	E_VERCOS_1        = 10525
	E_VERCOS_2        = 10526
	E_VERCOS_3        = 10527
	E_AVERCOS_1       = 10528
	E_AVERCOS_2       = 10529
	E_AVERCOS_3       = 10530
	E_COVERCOS_1      = 10531
	E_COVERCOS_2      = 10532
	E_COVERCOS_3      = 10533
	E_ACOVERCOS_1     = 10534
	E_ACOVERCOS_2     = 10535
	E_ACOVERCOS_3     = 10536
	E_TAN_5           = 10537
	E_COT_5           = 10538
	E_COT_6           = 10539
	E_SEC_5           = 10540
	E_CSC_5           = 10541
	E_CSC_6           = 10542
	E_ERROR_3         = 10543
	E_ERROR_4         = 10544
	E_STRERROR_3      = 10545
	E_STRERROR_4      = 10546
	E_STRERROR_5      = 10547
	E_ERRNO_1         = 10548
	E_ERRNO_2         = 10549
	E_ERRNO_3         = 10550
	E_ERRNO_4         = 10551
	E_ERRSYM_1        = 10552
	E_ERRSYM_2        = 10553
	E_ERRSYM_3        = 10554
	E_ERRSYM_4        = 10555
	E_ERRSYM_5        = 10556
	E_HAVERSIN_1      = 10557
	E_HAVERSIN_2      = 10558
	E_HAVERSIN_3      = 10559
	E_AHAVERSIN_1     = 10560
	E_AHAVERSIN_2     = 10561
	E_AHAVERSIN_3     = 10562
	E_HACOVERSIN_1    = 10563
	E_HACOVERSIN_2    = 10564
	E_HACOVERSIN_3    = 10565
	E_AHACOVERSIN_1   = 10566
	E_AHACOVERSIN_2   = 10567
	E_AHACOVERSIN_3   = 10568
	E_HAVERCOS_1      = 10569
	E_HAVERCOS_2      = 10570
	E_HAVERCOS_3      = 10571
	E_AHAVERCOS_1     = 10572
	E_AHAVERCOS_2     = 10573
	E_AHAVERCOS_3     = 10574
	E_HACOVERCOS_1    = 10575
	E_HACOVERCOS_2    = 10576
	E_HACOVERCOS_3    = 10577
	E_AHACOVERCOS_1   = 10578
	E_AHACOVERCOS_2   = 10579
	E_AHACOVERCOS_3   = 10580
	E_EXSEC_1         = 10581
	E_EXSEC_2         = 10582
	E_EXSEC_3         = 10583
	E_AEXSEC_1        = 10584
	E_AEXSEC_2        = 10585
	E_AEXSEC_3        = 10586
	E_EXCSC_1         = 10587
	E_EXCSC_2         = 10588
	E_EXCSC_3         = 10589
	E_EXCSC_4         = 10590
	E_AEXCSC_1        = 10591
	E_AEXCSC_2        = 10592
	E_AEXCSC_3        = 10593
	E_CRD_1           = 10594
	E_CRD_2           = 10595
	E_CRD_3           = 10596
	E_ACRD_1          = 10597
	E_ACRD_2          = 10598
	E_ACRD_3          = 10599
	E_CAS_1           = 10600
	E_CAS_2           = 10601
	E_CAS_3           = 10602
	E_CIS_1           = 10603
	E_CIS_2           = 10604
	E_CIS_3           = 10605
	E_LN_3            = 10606
	E_LOG_5           = 10607
	E_LOG2_4          = 10608
	E_LOGN_6          = 10609
	E_INVALID_DEREF   = 10610
	E_INVALID_ADDR_OP = 10611
)

type errtbl struct {
	errnum int
	errsym string
	errmsg string
}

// errorTable lists the computation errors, indexed by code - E__BASE.
var errorTable = []errtbl{
	{10000, "E__BASE", "No error"},
	{10001, "E_DIVBYZERO", "Division by zero"},
	{10002, "E_ZERODIVZERO", "Indeterminate (0/0)"},
	{10003, "E_ADD", "Bad arguments for +"},
	{10004, "E_SUB", "Bad arguments for binary -"},
	{10005, "E_MUL", "Bad arguments for *"},
	{10006, "E_DIV", "Bad arguments for /"},
	{10007, "E_NEG", "Bad argument for unary -"},
	{10008, "E_SQUARE", "Bad argument for squaring"},
	{10009, "E_INV", "Bad argument for inverse"},
	{10010, "E_INCV", "Bad argument for ++"},
	{10011, "E_DECV", "Bad argument for --"},
	{10012, "E_INT", "Bad argument for int"},
	{10013, "E_FRAC", "Bad argument for frac"},
	{10014, "E_CONJ", "Bad argument for conj"},
	{10015, "E_APPR_1", "Bad first argument for appr"},
	{10016, "E_APPR_2", "Bad second argument for appr"},
	{10017, "E_APPR_3", "Bad third argument for appr"},
	{10018, "E_ROUND_1", "Bad first argument for round"},
	{10019, "E_ROUND_2", "Bad second argument for round"},
	{10020, "E_ROUND_3", "Bad third argument for round"},
	{10021, "E_BROUND_1", "Bad first argument for bround"},
	{10022, "E_BROUND_2", "Bad second argument for bround"},
	{10023, "E_BROUND_3", "Bad third argument for bround"},
	{10024, "E_SQRT_1", "Bad first argument for sqrt"},
	{10025, "E_SQRT_2", "Bad second argument for sqrt"},
	{10026, "E_SQRT_3", "Bad third argument for sqrt"},
	{10027, "E_ROOT_1", "Bad first argument for root"},
	{10028, "E_ROOT_2", "Bad second argument for root"},
	{10029, "E_ROOT_3", "Bad third argument for root"},
	{10030, "E_NORM", "Bad argument for norm"},
	{10031, "E_SHIFT_1", "Bad first argument for << or >>"},
	{10032, "E_SHIFT_2", "Bad second argument for << or >>"},
	{10033, "E_SCALE_1", "Bad first argument for scale"},
	{10034, "E_SCALE_2", "Bad second argument for scale"},
	{10035, "E_POWI_1", "Bad first argument for ^"},
	{10036, "E_POWI_2", "Bad second argument for ^"},
	{10037, "E_POWER_1", "Bad first argument for power"},
	{10038, "E_POWER_2", "Bad second argument for power"},
	{10039, "E_POWER_3", "Bad third argument for power"},
	{10040, "E_QUO_1", "Bad first argument for quo or //"},
	{10041, "E_QUO_2", "Bad second argument for quo or //"},
	{10042, "E_QUO_3", "Bad third argument for quo"},
	{10043, "E_MOD_1", "Bad first argument for mod or %"},
	{10044, "E_MOD_2", "Bad second argument for mod or %"},
	{10045, "E_MOD_3", "Bad third argument for mod"},
	{10046, "E_SGN", "Bad argument for sgn"},
	{10047, "E_ABS_1", "Bad first argument for abs"},
	{10048, "E_ABS_2", "Bad second argument for abs"},
	{10049, "E_EVAL", "Scan error in argument for eval"},
	{10050, "E_STR", "Non-simple type for str"},
	{10051, "E_EXP_1", "Non-real epsilon for exp"},
	{10052, "E_EXP_2", "Bad first argument for exp"},
	{10053, "E_FPUTC_1", "Non-file first argument for fputc"},
	{10054, "E_FPUTC_2", "Bad second argument for fputc"},
	{10055, "E_FPUTC_3", "File not open for writing for fputc"},
	{10056, "E_FGETC_1", "Non-file first argument for fgetc"},
	{10057, "E_FGETC_2", "File not open for reading for fgetc"},
	{10058, "E_FOPEN_1", "Non-string arguments for fopen"},
	{10059, "E_FOPEN_2", "Unrecognized mode for fopen"},
	{10060, "E_FREOPEN_1", "Non-file first argument for freopen"},
	{10061, "E_FREOPEN_2", "Non-string or unrecognized mode for freopen"},
	{10062, "E_FREOPEN_3", "Non-string third argument for freopen"},
	{10063, "E_FCLOSE_1", "Non-file argument for fclose"},
	{10064, "E_FFLUSH", "Non-file argument for fflush"},
	{10065, "E_FPUTS_1", "Non-file first argument for fputs"},
	{10066, "E_FPUTS_2", "Non-string argument after first for fputs"},
	{10067, "E_FPUTS_3", "File not open for writing for fputs"},
	{10068, "E_FGETS_1", "Non-file argument for fgets"},
	{10069, "E_FGETS_2", "File not open for reading for fgets"},
	{10070, "E_FPUTSTR_1", "Non-file first argument for fputstr"},
	{10071, "E_FPUTSTR_2", "Non-string argument after first for fputstr"},
	{10072, "E_FPUTSTR_3", "File not open for writing for fputstr"},
	{10073, "E_FGETSTR_1", "Non-file first argument for fgetstr"},
	{10074, "E_FGETSTR_2", "File not open for reading for fgetstr"},
	{10075, "E_FGETLINE_1", "Non-file  argument for fgetline"},
	{10076, "E_FGETLINE_2", "File not open for reading for fgetline"},
	{10077, "E_FGETFIELD_1", "Non-file argument for fgetfield"},
	{10078, "E_FGETFIELD_2", "File not open for reading for fgetfield"},
	{10079, "E_REWIND_1", "Non-file argument for rewind"},
	{10080, "E_FILES", "Non-integer argument for files"},
	{10081, "E_PRINTF_1", "Non-string fmt argument for fprint"},
	{10082, "E_PRINTF_2", "Stdout not open for writing to ???"},
	{10083, "E_FPRINTF_1", "Non-file first argument for fprintf"},
	{10084, "E_FPRINTF_2", "Non-string second (fmt) argument for fprintf"},
	{10085, "E_FPRINTF_3", "File not open for writing for fprintf"},
	{10086, "E_STRPRINTF_1", "Non-string first (fmt) argument for strprintf"},
	{10087, "E_STRPRINTF_2", "Error in attempting strprintf ???"},
	{10088, "E_FSCAN_1", "Non-file first argument for fscan"},
	{10089, "E_FSCAN_2", "File not open for reading for fscan"},
	{10090, "E_STRSCAN", "Non-string first argument for strscan"},
	{10091, "E_FSCANF_1", "Non-file first argument for fscanf"},
	{10092, "E_FSCANF_2", "Non-string second (fmt) argument for fscanf"},
	{10093, "E_FSCANF_3", "Non-lvalue argument after second for fscanf"},
	{10094, "E_FSCANF_4", "File not open for reading or other error for fscanf"},
	{10095, "E_STRSCANF_1", "Non-string first argument for strscanf"},
	{10096, "E_STRSCANF_2", "Non-string second (fmt) argument for strscanf"},
	{10097, "E_STRSCANF_3", "Non-lvalue argument after second for strscanf"},
	{10098, "E_STRSCANF_4", "Some error in attempting strscanf ???"},
	{10099, "E_SCANF_1", "Non-string first (fmt) argument for scanf"},
	{10100, "E_SCANF_2", "Non-lvalue argument after first for scanf"},
	{10101, "E_SCANF_3", "Some error in attempting scanf ???"},
	{10102, "E_FTELL_1", "Non-file argument for ftell"},
	{10103, "E_FTELL_2", "File not open or other error for ftell"},
	{10104, "E_FSEEK_1", "Non-file first argument for fseek"},
	{10105, "E_FSEEK_2", "Non-integer or negative second argument for fseek"},
	{10106, "E_FSEEK_3", "File not open or other error for fseek"},
	{10107, "E_FSIZE_1", "Non-file argument for fsize"},
	{10108, "E_FSIZE_2", "File not open or other error for fsize"},
	{10109, "E_FEOF_1", "Non-file argument for feof"},
	{10110, "E_FEOF_2", "File not open or other error for feof"},
	{10111, "E_FERROR_1", "Non-file argument for ferror"},
	{10112, "E_FERROR_2", "File not open or other error for ferror"},
	{10113, "E_UNGETC_1", "Non-file argument for ungetc"},
	{10114, "E_UNGETC_2", "File not open for reading for ungetc"},
	{10115, "E_UNGETC_3", "Bad second argument or other error for ungetc"},
	{10116, "E_BIGEXP", "Exponent too big in scanning"},
	{10117, "E_ISATTY_1", "UNUSED ERROR: E_ISATTY_1 is no longer used"},
	{10118, "E_ISATTY_2", "UNUSED ERROR: E_ISATTY_2 is no longer used"},
	{10119, "E_ACCESS_1", "Non-string first argument for access"},
	{10120, "E_ACCESS_2", "Bad second argument for access"},
	{10121, "E_SEARCH_1", "Bad first argument for search"},
	{10122, "E_SEARCH_2", "Bad second argument for search"},
	{10123, "E_SEARCH_3", "Bad third argument for search"},
	{10124, "E_SEARCH_4", "Bad fourth argument for search"},
	{10125, "E_SEARCH_5", "Cannot find off_t for search"},
	{10126, "E_SEARCH_6", "File not readable for search"},
	{10127, "E_RSEARCH_1", "Bad first argument for rsearch"},
	{10128, "E_RSEARCH_2", "Bad second argument for rsearch"},
	{10129, "E_RSEARCH_3", "Bad third argument for rsearch"},
	{10130, "E_RSEARCH_4", "Bad fourth argument for rsearch"},
	{10131, "E_RSEARCH_5", "Cannot find off_t for rsearch"},
	{10132, "E_RSEARCH_6", "File not readable for rsearch"},
	{10133, "E_MANYOPEN", "Too many open files"},
	{10134, "E_REWIND_2", "Attempt to rewind a file that is not open"},
	{10135, "E_STRERROR_1", "Bad argument type for strerror"},
	{10136, "E_STRERROR_2", "Numeric argument is outside valid errnum range for strerror"},
	{10137, "E_COS_1", "Bad epsilon for cos"},
	{10138, "E_COS_2", "Bad first argument for cos"},
	{10139, "E_SIN_1", "Bad epsilon for sin"},
	{10140, "E_SIN_2", "Bad first argument for sin"},
	{10141, "E_EVAL_2", "Non-string argument for eval"},
	{10142, "E_ARG_1", "Bad epsilon for arg"},
	{10143, "E_ARG_2", "Bad first argument for arg"},
	{10144, "E_POLAR_1", "Non-real argument for polar"},
	{10145, "E_POLAR_2", "Bad epsilon for polar"},
	{10146, "E_FCNT", "UNUSED ERROR: Non-integral argument for fcnt"},
	{10147, "E_MATFILL_1", "Non-variable first argument for matfill"},
	{10148, "E_MATFILL_2", "Non-matrix first argument-value for matfill"},
	{10149, "E_MATDIM", "Non-matrix argument for matdim"},
	{10150, "E_MATSUM", "Non-matrix argument for matsum"},
	{10151, "E_ISIDENT", "UNUSED ERROR: E_ISIDENT is no longer used"},
	{10152, "E_MATTRANS_1", "Non-matrix argument for mattrans"},
	{10153, "E_MATTRANS_2", "Non-two-dimensional matrix for mattrans"},
	{10154, "E_DET_1", "Non-matrix argument for det"},
	{10155, "E_DET_2", "Matrix for det not of dimension 2"},
	{10156, "E_DET_3", "Non-square matrix for det"},
	{10157, "E_MATMIN_1", "Non-matrix first argument for matmin"},
	{10158, "E_MATMIN_2", "Non-positive-integer second argument for matmin"},
	{10159, "E_MATMIN_3", "Second argument for matmin exceeds dimension"},
	{10160, "E_MATMAX_1", "Non-matrix first argument for matmin"},
	{10161, "E_MATMAX_2", "Second argument for matmax not positive integer"},
	{10162, "E_MATMAX_3", "Second argument for matmax exceeds dimension"},
	{10163, "E_CP_1", "Non-matrix argument for cp"},
	{10164, "E_CP_2", "Non-one-dimensional matrix for cp"},
	{10165, "E_CP_3", "Matrix size not 3 for cp"},
	{10166, "E_DP_1", "Non-matrix argument for dp"},
	{10167, "E_DP_2", "Non-one-dimensional matrix for dp"},
	{10168, "E_DP_3", "Different-size matrices for dp"},
	{10169, "E_STRLEN", "Non-string argument for strlen"},
	{10170, "E_STRCAT", "Non-string argument for strcat"},
	{10171, "E_SUBSTR_1", "Non-string first argument for strcat"},
	{10172, "E_SUBSTR_2", "Non-non-negative integer second argument for strcat"},
	{10173, "E_CHAR", "Bad argument for char"},
	{10174, "E_ORD", "Non-string argument for ord"},
	{10175, "E_INSERT_1", "Non-list-variable first argument for insert"},
	{10176, "E_INSERT_2", "Non-integral second argument for insert"},
	{10177, "E_PUSH", "Non-list-variable first argument for push"},
	{10178, "E_APPEND", "Non-list-variable first argument for append"},
	{10179, "E_DELETE_1", "Non-list-variable first argument for delete"},
	{10180, "E_DELETE_2", "Non-integral second argument for delete"},
	{10181, "E_POP", "Non-list-variable argument for pop"},
	{10182, "E_REMOVE", "Non-list-variable argument for remove"},
	{10183, "E_LN_1", "Bad epsilon argument for ln"},
	{10184, "E_LN_2", "Non-numeric first argument for ln"},
	{10185, "E_ERROR_1", "Invalid argument type for error"},
	{10186, "E_ERROR_2", "Numeric argument is outside valid errnum range for error"},
	{10187, "E_EVAL_3", "Attempt to eval at maximum input depth"},
	{10188, "E_EVAL_4", "Unable to open string for reading"},
	{10189, "E_RM_1", "First argument for rm is not a non-empty string"},
	{10190, "E_RM_2", "UNUSED ERROR: Unable to remove a file"},
	{10191, "E_RDPERM", "UNUSED ERROR: Operation allowed because calc mode disallows read operations"},
	{10192, "E_WRPERM", "Operation allowed because calc mode disallows write operations"},
	{10193, "E_EXPERM", "UNUSED ERROR: Operation allowed because calc mode disallows exec operations"},
	{10194, "E_MIN", "Unordered arguments for min"},
	{10195, "E_MAX", "Unordered arguments for max"},
	{10196, "E_LISTMIN", "Unordered items for minimum of list"},
	{10197, "E_LISTMAX", "Unordered items for maximum of list"},
	{10198, "E_SIZE", "Size undefined for argument type"},
	{10199, "E_NO_C_ARG", "Calc must be run with a -C argument to use custom function"},
	{10200, "E_NO_CUSTOM", "Calc was built with custom functions disabled"},
	{10201, "E_UNK_CUSTOM", "Custom function unknown, try: show custom"},
	{10202, "E_BLK_1", "Non-integral length for block"},
	{10203, "E_BLK_2", "Negative or too-large length for block"},
	{10204, "E_BLK_3", "Non-integral chunksize for block"},
	{10205, "E_BLK_4", "Negative or too-large chunksize for block"},
	{10206, "E_BLKFREE_1", "Named block does not exist for blkfree"},
	{10207, "E_BLKFREE_2", "Non-integral id specification for blkfree"},
	{10208, "E_BLKFREE_3", "Block with specified id does not exist"},
	{10209, "E_BLKFREE_4", "Block already freed"},
	{10210, "E_BLKFREE_5", "No-realloc protection prevents blkfree"},
	{10211, "E_BLOCKS_1", "Non-integer argument for blocks"},
	{10212, "E_BLOCKS_2", "Non-allocated index number for blocks"},
	{10213, "E_COPY_01", "Non-integer or negative source index for copy"},
	{10214, "E_COPY_02", "Source index too large for copy"},
	{10215, "E_COPY_03", "UNUSED ERROR: E_COPY_03 is no longer used"},
	{10216, "E_COPY_04", "Non-integer or negative number for copy"},
	{10217, "E_COPY_05", "Number too large for copy"},
	{10218, "E_COPY_06", "Non-integer or negative destination index for copy"},
	{10219, "E_COPY_07", "Destination index too large for copy"},
	{10220, "E_COPY_08", "Freed block source for copy"},
	{10221, "E_COPY_09", "Unsuitable source type for copy"},
	{10222, "E_COPY_10", "Freed block destination for copy"},
	{10223, "E_COPY_11", "Unsuitable destination type for copy"},
	{10224, "E_COPY_12", "Incompatible source and destination for copy"},
	{10225, "E_COPY_13", "No-copy-from source variable"},
	{10226, "E_COPY_14", "No-copy-to destination variable"},
	{10227, "E_COPY_15", "No-copy-from source named block"},
	{10228, "E_COPY_16", "No-copy-to destination named block"},
	{10229, "E_COPY_17", "No-relocate destination for copy"},
	{10230, "E_COPYF_1", "File not open for copy"},
	{10231, "E_COPYF_2", "fseek or fsize failure for copy"},
	{10232, "E_COPYF_3", "fwrite error for copy"},
	{10233, "E_COPYF_4", "fread error for copy"},
	{10234, "E_PROTECT_1", "Non-variable first argument for protect"},
	{10235, "E_PROTECT_2", "Bad second argument for protect"},
	{10236, "E_PROTECT_3", "Bad third argument for protect"},
	{10237, "E_MATFILL_3", "No-copy-to destination for matfill"},
	{10238, "E_MATFILL_4", "No-assign-from source for matfill"},
	{10239, "E_MATTRACE_1", "Non-matrix argument for mattrace"},
	{10240, "E_MATTRACE_2", "Non-two-dimensional argument for mattrace"},
	{10241, "E_MATTRACE_3", "Non-square argument for mattrace"},
	{10242, "E_TAN_1", "Bad epsilon for tan"},
	{10243, "E_TAN_2", "Bad argument for tan"},
	{10244, "E_COT_1", "Bad epsilon for cot"},
	{10245, "E_COT_2", "Bad argument for cot"},
	{10246, "E_SEC_1", "Bad epsilon for sec"},
	{10247, "E_SEC_2", "Bad argument for sec"},
	{10248, "E_CSC_1", "Bad epsilon for csc"},
	{10249, "E_CSC_2", "Bad argument for csc"},
	{10250, "E_SINH_1", "Bad epsilon for sinh"},
	{10251, "E_SINH_2", "Bad argument for sinh"},
	{10252, "E_COSH_1", "Bad epsilon for cosh"},
	{10253, "E_COSH_2", "Bad argument for cosh"},
	{10254, "E_TANH_1", "Bad epsilon for tanh"},
	{10255, "E_TANH_2", "Bad argument for tanh"},
	{10256, "E_COTH_1", "Bad epsilon for coth"},
	{10257, "E_COTH_2", "Bad argument for coth"},
	{10258, "E_SECH_1", "Bad epsilon for sech"},
	{10259, "E_SECH_2", "Bad argument for sech"},
	{10260, "E_CSCH_1", "Bad epsilon for csch"},
	{10261, "E_CSCH_2", "Bad argument for csch"},
	{10262, "E_ASIN_1", "Bad epsilon for asin"},
	{10263, "E_ASIN_2", "Bad argument for asin"},
	{10264, "E_ACOS_1", "Bad epsilon for acos"},
	{10265, "E_ACOS_2", "Bad argument for acos"},
	{10266, "E_ATAN_1", "Bad epsilon for atan"},
	{10267, "E_ATAN_2", "Bad argument for atan"},
	{10268, "E_ACOT_1", "Bad epsilon for acot"},
	{10269, "E_ACOT_2", "Bad argument for acot"},
	{10270, "E_ASEC_1", "Bad epsilon for asec"},
	{10271, "E_ASEC_2", "Bad argument for asec"},
	{10272, "E_ACSC_1", "Bad epsilon for acsc"},
	{10273, "E_ACSC_2", "Bad argument for acsc"},
	{10274, "E_ASINH_1", "Bad epsilon for asin"},
	{10275, "E_ASINH_2", "Bad argument for asinh"},
	{10276, "E_ACOSH_1", "Bad epsilon for acosh"},
	{10277, "E_ACOSH_2", "Bad argument for acosh"},
	{10278, "E_ATANH_1", "Bad epsilon for atanh"},
	{10279, "E_ATANH_2", "Bad argument for atanh"},
	{10280, "E_ACOTH_1", "Bad epsilon for acoth"},
	{10281, "E_ACOTH_2", "Bad argument for acoth"},
	{10282, "E_ASECH_1", "UNUSED ERROR: Bad epsilon for asech"},
	{10283, "E_ASECH_2", "Bad argument for asech"},
	{10284, "E_ACSCH_1", "Bad epsilon for acsch"},
	{10285, "E_ACSCH_2", "Bad argument for acsch"},
	{10286, "E_GD_1", "Bad epsilon for gd"},
	{10287, "E_GD_2", "Bad argument for gd"},
	{10288, "E_AGD_1", "Bad epsilon for agd"},
	{10289, "E_AGD_2", "Bad argument for agd"},
	{10290, "E_LOGINF", "Log of zero or infinity"},
	{10291, "E_STRADD", "String addition failure"},
	{10292, "E_STRMUL", "String multiplication failure"},
	{10293, "E_STRNEG", "String reversal failure"},
	{10294, "E_STRSUB", "String subtraction failure"},
	{10295, "E_BIT_1", "Bad argument type for bit"},
	{10296, "E_BIT_2", "Index too large for bit"},
	{10297, "E_SETBIT_1", "Non-integer second argument for setbit"},
	{10298, "E_SETBIT_2", "Out-of-range index for setbit"},
	{10299, "E_SETBIT_3", "Non-string first argument for setbit"},
	{10300, "E_OR", "Bad argument for or"},
	{10301, "E_AND", "Bad argument for and"},
	{10302, "E_STROR", "Allocation failure for string or"},
	{10303, "E_STRAND", "Allocation failure for string and"},
	{10304, "E_XOR", "Bad argument for xorvalue"},
	{10305, "E_COMP", "Bad argument for comp"},
	{10306, "E_STRDIFF", "Allocation failure for string diff"},
	{10307, "E_STRCOMP", "Allocation failure for string comp"},
	{10308, "E_SEG_1", "Bad first argument for segment"},
	{10309, "E_SEG_2", "Bad second argument for segment"},
	{10310, "E_SEG_3", "Bad third argument for segment"},
	{10311, "E_STRSEG", "Failure for string segment"},
	{10312, "E_HIGHBIT_1", "Bad argument type for highbit"},
	{10313, "E_HIGHBIT_2", "Non-integer argument for highbit"},
	{10314, "E_LOWBIT_1", "Bad argument type for lowbit"},
	{10315, "E_LOWBIT_2", "Non-integer argument for lowbit"},
	{10316, "E_CONTENT", "Bad argument type for unary hash op"},
	{10317, "E_HASHOP", "Bad argument type for binary hash op"},
	{10318, "E_HEAD_1", "Bad first argument for head"},
	{10319, "E_HEAD_2", "Bad second argument for head"},
	{10320, "E_STRHEAD", "Failure for strhead"},
	{10321, "E_TAIL_1", "Bad first argument for tail"},
	{10322, "E_TAIL_2", "UNUSED ERROR: Bad second argument for tail"},
	{10323, "E_STRTAIL", "Failure for strtail"},
	{10324, "E_STRSHIFT", "Failure for strshift"},
	{10325, "E_STRCMP", "Non-string argument for strcmp"},
	{10326, "E_STRNCMP", "Bad argument type for strncmp"},
	{10327, "E_XOR_1", "Varying types of argument for xor"},
	{10328, "E_XOR_2", "Bad argument type for xor"},
	{10329, "E_STRCPY", "Bad argument type for strcpy"},
	{10330, "E_STRNCPY", "Bad argument type for strncpy"},
	{10331, "E_BACKSLASH", "Bad argument type for unary backslash"},
	{10332, "E_SETMINUS", "Bad argument type for setminus"},
	{10333, "E_INDICES_1", "Bad first argument type for indices"},
	{10334, "E_INDICES_2", "Bad second argument for indices"},
	{10335, "E_EXP_3", "Too-large re(argument) for exp"},
	{10336, "E_SINH_3", "Too-large re(argument) for sinh"},
	{10337, "E_COSH_3", "Too-large re(argument) for cosh"},
	{10338, "E_SIN_3", "Too-large im(argument) for sin"},
	{10339, "E_COS_3", "Too-large im(argument) for cos"},
	{10340, "E_GD_3", "Infinite or too-large result for gd"},
	{10341, "E_AGD_3", "Infinite or too-large result for agd"},
	{10342, "E_POWER_4", "Too-large value for power"},
	{10343, "E_ROOT_4", "Too-large value for root"},
	{10344, "E_DGT_1", "Non-real first arg for digit"},
	{10345, "E_DGT_2", "Non-integral second arg for digit"},
	{10346, "E_DGT_3", "Bad third arg for digit"},
	{10347, "E_PLCS_1", "Bad first argument for places"},
	{10348, "E_PLCS_2", "Bad second argument for places"},
	{10349, "E_DGTS_1", "Bad first argument for digits"},
	{10350, "E_DGTS_2", "Bad second argument for digits"},
	{10351, "E_ILOG", "Bad first argument for ilog"},
	{10352, "E_ILOGB", "Bad second argument for ilog"},
	{10353, "E_IBASE10_LOG", "Bad argument for ilog10"},
	{10354, "E_IBASE2_LOG", "Bad argument for ilog2"},
	{10355, "E_COMB_1", "Non-integer second arg for comb"},
	{10356, "E_COMB_2", "Too-large second arg for comb"},
	{10357, "E_CTLN", "Bad argument for catalan"},
	{10358, "E_BERN", "Bad argument for bern"},
	{10359, "E_EULER", "Bad argument for euler"},
	{10360, "E_SLEEP", "Bad argument for sleep"},
	{10361, "E_TTY", "calc_tty failure"},
	{10362, "E_ASSIGN_1", "No-copy-to destination for octet assign"},
	{10363, "E_ASSIGN_2", "No-copy-from source for octet assign"},
	{10364, "E_ASSIGN_3", "No-change destination for octet assign"},
	{10365, "E_ASSIGN_4", "Non-variable destination for assign"},
	{10366, "E_ASSIGN_5", "No-assign-to destination for assign"},
	{10367, "E_ASSIGN_6", "No-assign-from source for assign"},
	{10368, "E_ASSIGN_7", "No-change destination for assign"},
	{10369, "E_ASSIGN_8", "No-type-change destination for assign"},
	{10370, "E_ASSIGN_9", "No-error-value destination for assign"},
	{10371, "E_SWAP_1", "No-copy argument for octet swap"},
	{10372, "E_SWAP_2", "No-assign-to-or-from argument for swap"},
	{10373, "E_SWAP_3", "Non-lvalue argument for swap"},
	{10374, "E_QUOMOD_1", "Non-lvalue argument 3 or 4 for quomod"},
	{10375, "E_QUOMOD_2", "Non-real-number arg 1 or 2 or bad arg 5 for quomod"},
	{10376, "E_QUOMOD_3", "No-assign-to argument 3 or 4 for quomod"},
	{10377, "E_PREINC_1", "No-copy-to or no-change argument for octet preinc"},
	{10378, "E_PREINC_2", "Non-variable argument for preinc"},
	{10379, "E_PREINC_3", "No-assign-to or no-change argument for preinc"},
	{10380, "E_PREDEC_1", "No-copy-to or no-change argument for octet predec"},
	{10381, "E_PREDEC_2", "Non-variable argument for predec"},
	{10382, "E_PREDEC_3", "No-assign-to or no-change argument for predec"},
	{10383, "E_POSTINC_1", "No-copy-to or no-change argument for octet postinc"},
	{10384, "E_POSTINC_2", "Non-variable argument for postinc"},
	{10385, "E_POSTINC_3", "No-assign-to or no-change argument for postinc"},
	{10386, "E_POSTDEC_1", "No-copy-to or no-change argument for octet postdec"},
	{10387, "E_POSTDEC_2", "Non-variable argument for postdec"},
	{10388, "E_POSTDEC_3", "No-assign-to or no-change argument for postdec"},
	{10389, "E_INIT_01", "Error-type structure for initialization"},
	{10390, "E_INIT_02", "No-copy-to structure for initialization"},
	{10391, "E_INIT_03", "Too many initializer values"},
	{10392, "E_INIT_04", "Attempt to initialize freed named block"},
	{10393, "E_INIT_05", "Bad structure type for initialization"},
	{10394, "E_INIT_06", "No-assign-to element for initialization"},
	{10395, "E_INIT_07", "No-change element for initialization"},
	{10396, "E_INIT_08", "No-type-change element for initialization"},
	{10397, "E_INIT_09", "No-error-value element for initialization"},
	{10398, "E_INIT_10", "No-assign-or-copy-from source for initialization"},
	{10399, "E_LIST_1", "No-relocate for list insert"},
	{10400, "E_LIST_2", "No-relocate for list delete"},
	{10401, "E_LIST_3", "No-relocate for list push"},
	{10402, "E_LIST_4", "No-relocate for list append"},
	{10403, "E_LIST_5", "No-relocate for list pop"},
	{10404, "E_LIST_6", "No-relocate for list remove"},
	{10405, "E_MODIFY_1", "Non-variable first argument for modify"},
	{10406, "E_MODIFY_2", "Non-string second argument for modify"},
	{10407, "E_MODIFY_3", "No-change first argument for modify"},
	{10408, "E_MODIFY_4", "Undefined function for modify"},
	{10409, "E_MODIFY_5", "Unacceptable type first argument for modify"},
	{10410, "E_FPATHOPEN_1", "Non-string arguments for fpathopen"},
	{10411, "E_FPATHOPEN_2", "Unrecognized mode for fpathopen"},
	{10412, "E_LOG_1", "Bad epsilon argument for log"},
	{10413, "E_LOG_2", "Non-numeric first argument for log"},
	{10414, "E_LOG_3", "Cannot calculate log for this value"},
	{10415, "E_FGETFILE_1", "Non-file argument for fgetfile"},
	{10416, "E_FGETFILE_2", "File argument for fgetfile not open for reading"},
	{10417, "E_FGETFILE_3", "Unable to set file position in fgetfile"},
	{10418, "E_ESTR", "UNUSED ERROR: Non-representable type for estr"},
	{10419, "E_STRCASECMP", "Non-string argument for strcasecmp"},
	{10420, "E_STRNCASECMP", "Bad argument type for strncasecmp"},
	{10421, "E_ISUPPER", "Bad argument for isupper"},
	{10422, "E_ISLOWER", "Bad argument for islower"},
	{10423, "E_ISALNUM", "Bad argument for isalnum"},
	{10424, "E_ISALPHA", "Bad argument for isalpha"},
	{10425, "E_ISASCII", "Bad argument for isascii"},
	{10426, "E_ISCNTRL", "Bad argument for iscntrl"},
	{10427, "E_ISDIGIT", "Bad argument for isdigit"},
	{10428, "E_ISGRAPH", "Bad argument for isgraph"},
	{10429, "E_ISPRINT", "Bad argument for isprint"},
	{10430, "E_ISPUNCT", "Bad argument for ispunct"},
	{10431, "E_ISSPACE", "Bad argument for isspace"},
	{10432, "E_ISXDIGIT", "Bad argument for isxdigit"},
	{10433, "E_STRTOUPPER", "Bad argument type for strtoupper"},
	{10434, "E_STRTOLOWER", "Bad argument type for strtolower"},
	{10435, "E_TAN_3", "UNUSED ERROR: Invalid value for calculating the sin numerator for tan"},
	{10436, "E_TAN_4", "UNUSED ERROR: Invalid value for calculating the cos denominator for tan"},
	{10437, "E_COT_3", "UNUSED ERROR: Invalid value for calculating the sin numerator for cot"},
	{10438, "E_COT_4", "UNUSED ERROR: Invalid value for calculating the cos denominator for cot"},
	{10439, "E_SEC_3", "UNUSED ERROR: Invalid value for calculating the cos reciprocal for sec"},
	{10440, "E_CSC_3", "UNUSED ERROR: Invalid value for calculating the sin reciprocal for csc"},
	{10441, "E_TANH_3", "Invalid value for calculating the sinh numerator for tanh"},
	{10442, "E_TANH_4", "Invalid value for calculating the cosh denominator for tanh"},
	{10443, "E_COTH_3", "Invalid value for calculating the sinh numerator for coth"},
	{10444, "E_COTH_4", "Invalid value for calculating the cosh denominator for coth"},
	{10445, "E_SECH_3", "Invalid value for calculating the cosh reciprocal for sech"},
	{10446, "E_CSCH_3", "Invalid value for calculating the sinh reciprocal for csch"},
	{10447, "E_ASIN_3", "Invalid value for calculating asin"},
	{10448, "E_ACOS_3", "Invalid value for calculating acos"},
	{10449, "E_ASINH_3", "Invalid value for calculating asinh"},
	{10450, "E_ACOSH_3", "Invalid value for calculating acosn"},
	{10451, "E_ATAN_3", "Invalid value for calculating atan"},
	{10452, "E_ACOT_3", "Invalid value for calculating acot"},
	{10453, "E_ASEC_3", "Invalid value for calculating asec"},
	{10454, "E_ACSC_3", "Invalid value for calculating acsc"},
	{10455, "E_ATANH_3", "Invalid value for calculating atan"},
	{10456, "E_ACOTH_3", "Invalid value for calculating acot"},
	{10457, "E_ASECH_3", "Invalid value for calculating asec"},
	{10458, "E_ACSCH_3", "Invalid value for calculating acsc"},
	{10459, "E_D2R_1", "Bad epsilon for converting degrees to radians"},
	{10460, "E_D2R_2", "Bad first argument converting degrees to radians"},
	{10461, "E_R2D_1", "Bad epsilon for converting radians to degrees"},
	{10462, "E_R2D_2", "Bad first argument converting radians to degrees"},
	{10463, "E_G2R_1", "Bad epsilon for converting gradians to radians"},
	{10464, "E_G2R_2", "Bad first argument converting gradians to radians"},
	{10465, "E_R2G_1", "Bad epsilon for converting radians to gradians"},
	{10466, "E_R2G_2", "Bad first argument converting radians to gradians"},
	{10467, "E_D2G_1", "Bad first argument converting degrees to gradians"},
	{10468, "E_G2D_1", "Bad first argument converting gradians to degrees"},
	{10469, "E_D2DMS_1", "Non-lvalue arguments 2, 3 or 4 for d2dms"},
	{10470, "E_D2DMS_2", "Non-real-number arg 1 for d2dms"},
	{10471, "E_D2DMS_3", "No-assign-to argument 2, 3 or 4 for d2dms"},
	{10472, "E_D2DMS_4", "Invalid rounding arg 5 for d2dms"},
	{10473, "E_D2DM_1", "Non-lvalue arguments 2 or 3 for d2dm"},
	{10474, "E_D2DM_2", "Non-real-number arg 1 for d2dm"},
	{10475, "E_D2DM_3", "No-assign-to argument 2 or 3 for d2dm"},
	{10476, "E_D2DM_4", "Invalid rounding arg 4 for d2dm"},
	{10477, "E_G2GMS_1", "Non-lvalue arguments 2, 3 or 4 for g2gms"},
	{10478, "E_G2GMS_2", "Non-real-number arg 1 for g2gms"},
	{10479, "E_G2GMS_3", "No-assign-to argument 2 or 3 for g2gms"},
	{10480, "E_G2GMS_4", "Invalid rounding arg 5 for g2gms"},
	{10481, "E_G2GM_1", "Non-lvalue arguments 2 or 3 for g2gm"},
	{10482, "E_G2GM_2", "Non-real-number arg 1 for g2gm"},
	{10483, "E_G2GM_3", "No-assign-to argument 2, 3 or 4 for g2gm"},
	{10484, "E_G2GM_4", "Invalid rounding arg 4 for g2gm"},
	{10485, "E_H2HMS_1", "Non-lvalue arguments 2, 3 or 4 for h2hms"},
	{10486, "E_H2HMS_2", "Non-real-number arg 1 for h2hms"},
	{10487, "E_H2HMS_3", "No-assign-to argument 2, 3 or 4 for h2hms"},
	{10488, "E_H2HMS_4", "Invalid rounding arg 5 for h2hms"},
	{10489, "E_H2HM_1", "Non-lvalue arguments 2 or 3 for h2hm"},
	{10490, "E_H2HM_2", "Non-real-number arg 1 for h2hm"},
	{10491, "E_H2HM_3", "No-assign-to argument 2 or 3 for h2hm"},
	{10492, "E_H2HM_4", "Invalid rounding arg 4 for h2hm"},
	{10493, "E_DMS2D_1", "Non-real-number arguments 1, 2 or 3 for dms2d"},
	{10494, "E_DMS2D_2", "Invalid rounding arg 4 for dms2d"},
	{10495, "E_DM2D_1", "Non-real-number arguments 1 or 2 for dm2d"},
	{10496, "E_DM2D_2", "Invalid rounding arg 4 for dm2d"},
	{10497, "E_GMS2G_1", "Non-real-number arguments 1, 2 or 3 for gms2g"},
	{10498, "E_GMS2G_2", "Invalid rounding arg 4 for gms2g"},
	{10499, "E_GM2G_1", "Non-real-number arguments 1 or 2 for gm2g"},
	{10500, "E_GM2G_2", "Invalid rounding arg 4 for gm2g"},
	{10501, "E_HMS2H_1", "Non-real-number arguments 1, 2 or 3 for hms2h"},
	{10502, "E_HMS2H_2", "Invalid rounding arg 4 for hms2h"},
	{10503, "E_HM2H_1", "UNUSED ERROR: Non-real-number arguments 1 or 2 for hm2h"},
	{10504, "E_HM2H_2", "UNUSED ERROR: Invalid rounding arg 4 for hm2h"},
	{10505, "E_LOG2_1", "Bad epsilon argument for log2"},
	{10506, "E_LOG2_2", "Non-numeric first argument for log2"},
	{10507, "E_LOG2_3", "Cannot calculate log2 for this value"},
	{10508, "E_LOGN_1", "Bad epsilon argument for logn"},
	{10509, "E_LOGN_2", "Non-numeric first argument for logn"},
	{10510, "E_LOGN_3", "Cannot calculate logn for this value"},
	{10511, "E_LOGN_4", "Cannot calculate logn for this log base"},
	{10512, "E_LOGN_5", "Non-numeric second argument for logn"},
	{10513, "E_VERSIN_1", "Bad epsilon for versin"},
	{10514, "E_VERSIN_2", "Bad first argument for versin"},
	{10515, "E_VERSIN_3", "Too-large im(argument) for versin"},
	{10516, "E_AVERSIN_1", "Bad epsilon for aversin"},
	{10517, "E_AVERSIN_2", "Bad first argument for aversin"},
	{10518, "E_AVERSIN_3", "Too-large im(argument) for aversin"},
	{10519, "E_COVERSIN_1", "Bad epsilon for coversin"},
	{10520, "E_COVERSIN_2", "Bad first argument for coversin"},
	{10521, "E_COVERSIN_3", "Too-large im(argument) for coversin"},
	{10522, "E_ACOVERSIN_1", "Bad epsilon for acoversin"},
	{10523, "E_ACOVERSIN_2", "Bad first argument for acoversin"},
	{10524, "E_ACOVERSIN_3", "Too-large im(argument) for acoversin"},
	{10525, "E_VERCOS_1", "Bad epsilon for vercos"},
	{10526, "E_VERCOS_2", "Bad first argument for vercos"},
	{10527, "E_VERCOS_3", "Too-large im(argument) for vercos"},
	{10528, "E_AVERCOS_1", "Bad epsilon for avercos"},
	{10529, "E_AVERCOS_2", "Bad first argument for avercos"},
	{10530, "E_AVERCOS_3", "Too-large im(argument) for avercos"},
	{10531, "E_COVERCOS_1", "Bad epsilon for covercos"},
	{10532, "E_COVERCOS_2", "Bad first argument for covercos"},
	{10533, "E_COVERCOS_3", "Too-large im(argument) for covercos"},
	{10534, "E_ACOVERCOS_1", "Bad epsilon for acovercos"},
	{10535, "E_ACOVERCOS_2", "Bad first argument for acovercos"},
	{10536, "E_ACOVERCOS_3", "Too-large im(argument) for acovercos"},
	{10537, "E_TAN_5", "Invalid complex argument for tan"},
	{10538, "E_COT_5", "Invalid zero argument for cot"},
	{10539, "E_COT_6", "Invalid complex argument for cot"},
	{10540, "E_SEC_5", "Invalid complex argument for sec"},
	{10541, "E_CSC_5", "Invalid zero argument for csc"},
	{10542, "E_CSC_6", "Invalid complex argument for csc"},
	{10543, "E_ERROR_3", "String argument is not a valid E_STRING for error"},
	{10544, "E_ERROR_4", "Numeric argument is not an integer for error"},
	{10545, "E_STRERROR_3", "String argument is not a valid E_STRING for strerror"},
	{10546, "E_STRERROR_4", "errnum_2_errmsg returned NULL as called from strerror"},
	{10547, "E_STRERROR_5", "Numeric argument is not an integer for strerror"},
	{10548, "E_ERRNO_1", "Invalid argument type for errno"},
	{10549, "E_ERRNO_2", "Numeric argument is outside valid errnum range for errno"},
	{10550, "E_ERRNO_3", "String argument is not a valid E_STRING for errno"},
	{10551, "E_ERRNO_4", "Numeric argument is not an integer for errno"},
	{10552, "E_ERRSYM_1", "Invalid argument type for errsym"},
	{10553, "E_ERRSYM_2", "Numeric argument is outside valid errnum range for errsym"},
	{10554, "E_ERRSYM_3", "String argument is not a valid E_STRING for errsym"},
	{10555, "E_ERRSYM_4", "Numeric argument is not an integer for errsym"},
	{10556, "E_ERRSYM_5", "Unable to create a valid E_STRING from the errnum for errsym"},
	{10557, "E_HAVERSIN_1", "Bad epsilon for haversin"},
	{10558, "E_HAVERSIN_2", "Bad first argument for haversin"},
	{10559, "E_HAVERSIN_3", "Too-large im(argument) for haversin"},
	{10560, "E_AHAVERSIN_1", "Bad epsilon for ahaversin"},
	{10561, "E_AHAVERSIN_2", "Bad first argument for ahaversin"},
	{10562, "E_AHAVERSIN_3", "Too-large im(argument) for ahaversin"},
	{10563, "E_HACOVERSIN_1", "Bad epsilon for hacoversin"},
	{10564, "E_HACOVERSIN_2", "Bad first argument for hacoversin"},
	{10565, "E_HACOVERSIN_3", "Too-large im(argument) for hacoversin"},
	{10566, "E_AHACOVERSIN_1", "Bad epsilon for ahacoversin"},
	{10567, "E_AHACOVERSIN_2", "Bad first argument for achaoversin"},
	{10568, "E_AHACOVERSIN_3", "Too-large im(argument) for ahacoversin"},
	{10569, "E_HAVERCOS_1", "Bad epsilon for havercos"},
	{10570, "E_HAVERCOS_2", "Bad first argument for havercos"},
	{10571, "E_HAVERCOS_3", "Too-large im(argument) for havercos"},
	{10572, "E_AHAVERCOS_1", "Bad epsilon for ahavercos"},
	{10573, "E_AHAVERCOS_2", "Bad first argument for ahavercos"},
	{10574, "E_AHAVERCOS_3", "Too-large im(argument) for ahavercos"},
	{10575, "E_HACOVERCOS_1", "Bad epsilon for hacovercos"},
	{10576, "E_HACOVERCOS_2", "Bad first argument for hacovercos"},
	{10577, "E_HACOVERCOS_3", "Too-large im(argument) for hacovercos"},
	{10578, "E_AHACOVERCOS_1", "Bad epsilon for ahacovercos"},
	{10579, "E_AHACOVERCOS_2", "Bad first argument for achaovercos"},
	{10580, "E_AHACOVERCOS_3", "Too-large im(argument) for ahacovercos"},
	{10581, "E_EXSEC_1", "Bad epsilon for exsec"},
	{10582, "E_EXSEC_2", "Bad argument for exsec"},
	{10583, "E_EXSEC_3", "Invalid complex argument for exsec"},
	{10584, "E_AEXSEC_1", "Bad epsilon for aexsec"},
	{10585, "E_AEXSEC_2", "Bad argument for aexsec"},
	{10586, "E_AEXSEC_3", "Invalid value for calculating aexsec"},
	{10587, "E_EXCSC_1", "Bad epsilon for excsc"},
	{10588, "E_EXCSC_2", "Bad argument for excsc"},
	{10589, "E_EXCSC_3", "Invalid zero argument for excsc"},
	{10590, "E_EXCSC_4", "Invalid complex argument for excsc"},
	{10591, "E_AEXCSC_1", "Bad epsilon for aexcsc"},
	{10592, "E_AEXCSC_2", "Bad argument for aexcsc"},
	{10593, "E_AEXCSC_3", "Invalid value for calculating aexcsc"},
	{10594, "E_CRD_1", "Bad epsilon for crd"},
	{10595, "E_CRD_2", "Bad argument for crd"},
	{10596, "E_CRD_3", "Invalid complex argument for crd"},
	{10597, "E_ACRD_1", "Bad epsilon for acrd"},
	{10598, "E_ACRD_2", "Bad argument for acrd"},
	{10599, "E_ACRD_3", "Invalid value for calculating acrd"},
	{10600, "E_CAS_1", "Bad epsilon for cas"},
	{10601, "E_CAS_2", "Bad argument for cas"},
	{10602, "E_CAS_3", "Invalid complex argument for cas"},
	{10603, "E_CIS_1", "Non-real epsilon for cis"},
	{10604, "E_CIS_2", "Bad first argument for cis"},
	{10605, "E_CIS_3", "Too-large re(argument) for cis"},
	{10606, "E_LN_3", "Cannot calculate ln of 0"},
	{10607, "E_LOG_5", "Cannot calculate log of 0"},
	{10608, "E_LOG2_4", "Cannot calculate log base 2 of 0"},
	{10609, "E_LOGN_6", "Cannot calculate log base n of 0"},
	{10610, "E_INVALID_DEREF", "Dereferencing a non-variable"},
	{10611, "E_INVALID_ADDR_OP", "Invalid arithmetic address operation"},
}

var privateErrorAlias = []errtbl{
	{E__NONE, "E__NONE", "calc_errno cleared: libc errno codes above here"},
	{E__BASE, "E__BASE", "calc computation error codes start above here"},
	{E__HIGHEST, "E__HIGHEST", "last calc computation error code"},
	{E__USERDEF, "E__USERDEF", "user defined error codes start here"},
	{E__USERMAX, "E__USERMAX", "maximum user defined error code"},
}

func isValidErrnum(errnum int) bool { return errnum >= E__NONE && errnum <= E__USERMAX }

func isErrnumInErrorTable(errnum int) bool { return errnum >= E__BASE && errnum <= E__HIGHEST }

func allDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// symChars reports whether s is an upper case letter followed by upper
// case letters, digits and underscores.
func symChars(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	return strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_") == ""
}

// errsym2Errnum converts an error symbol like E_ADD or E_123 to its code,
// NULL_ERRNUM if it is not valid.
func errsym2Errnum(errsym string) int {
	if !strings.HasPrefix(errsym, "E_") {
		return NULL_ERRNUM
	}
	rest := errsym[2:]
	if allDigits(rest) {
		if rest == "0" {
			return E__NONE
		}
		if rest[0] == '0' || len(rest) > 6 {
			return NULL_ERRNUM
		}
		n := 0
		fmt.Sscan(rest, &n)
		if !isValidErrnum(n) {
			return NULL_ERRNUM
		}
		return n
	}
	if strings.HasPrefix(rest, "_") && symChars(rest[1:]) {
		for _, e := range privateErrorAlias {
			if e.errsym == errsym {
				return e.errnum
			}
		}
	}
	if symChars(rest) {
		for _, e := range errorTable {
			if e.errsym == errsym {
				return e.errnum
			}
		}
	}
	return NULL_ERRNUM
}

// errnum2Errsym returns the symbol of an error code, "" if it is not valid.
func errnum2Errsym(errnum int) string {
	if !isValidErrnum(errnum) {
		return ""
	}
	if isErrnumInErrorTable(errnum) {
		return errorTable[errnum-E__BASE].errsym
	}
	return fmt.Sprintf("E_%d", errnum)
}

// errnum2Errmsg returns the message for an error code, "" if it is not
// valid.
func errnum2Errmsg(errnum int) string {
	switch {
	case !isValidErrnum(errnum):
		return ""
	case isErrnumInErrorTable(errnum):
		return errorTable[errnum-E__BASE].errmsg
	case errnum >= E__USERDEF:
		if s := nameNewerrorstr(errnum); s != "" {
			return s
		}
		return fmt.Sprintf("Unknown user error %d", errnum)
	case errnum == E__NONE:
		return "No error"
	case errnum < E__BASE:
		return strerror(errnum)
	}
	return fmt.Sprintf("Unknown error %d", errnum)
}

// strerror returns the system message for an errno value.
func strerror(errnum int) string {
	s := syscall.Errno(errnum).Error()
	if strings.HasPrefix(s, "errno ") {
		return fmt.Sprintf("Unknown error %d", errnum)
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func errsym2Errmsg(errsym string) string {
	errnum := errsym2Errnum(errsym)
	if !isValidErrnum(errnum) {
		return ""
	}
	return errnum2Errmsg(errnum)
}
