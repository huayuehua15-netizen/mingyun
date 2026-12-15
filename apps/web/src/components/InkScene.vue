<template>
  <div class="ink-scene mh-scene" aria-hidden="true">
    <svg viewBox="0 0 1440 460" preserveAspectRatio="xMidYMax slice">
      <defs>
        <filter id="mh-rough-soft" x="-8%" y="-14%" width="116%" height="132%">
          <feTurbulence type="fractalNoise" baseFrequency="0.02 0.06" numOctaves="3" seed="7" result="noise" />
          <feDisplacementMap in="SourceGraphic" in2="noise" scale="9" xChannelSelector="R" yChannelSelector="G" />
        </filter>
        <filter id="mh-rough" x="-8%" y="-14%" width="116%" height="132%">
          <feTurbulence type="fractalNoise" baseFrequency="0.026 0.09" numOctaves="4" seed="19" result="noise" />
          <feDisplacementMap in="SourceGraphic" in2="noise" scale="16" xChannelSelector="R" yChannelSelector="G" />
        </filter>
        <filter id="mh-rough-ink" x="-10%" y="-16%" width="120%" height="136%">
          <feTurbulence type="fractalNoise" baseFrequency="0.05 0.12" numOctaves="4" seed="31" result="noise" />
          <feDisplacementMap in="SourceGraphic" in2="noise" scale="7" xChannelSelector="R" yChannelSelector="G" />
        </filter>
      </defs>

      <circle class="mh-sun" cx="1118" cy="158" r="50" />

      <g class="mh-birds">
        <path d="M986 176 q 11 -7 22 0 q 11 -7 22 0" />
        <path d="M1044 202 q 8 -5 16 0 q 8 -5 16 0" />
        <path d="M944 218 q 7 -4 14 0 q 7 -4 14 0" />
      </g>

      <!-- 远峰：主峰偏左，右侧留白与日轮 -->
      <path
        class="mh-ridge mh-ridge--far"
        filter="url(#mh-rough-soft)"
        d="M-40 386 C 18 368 52 342 82 326 C 110 312 130 274 156 234 C 172 210 186 174 208 138 C 216 124 228 124 236 140 C 258 186 272 226 292 248 C 312 270 334 254 356 234 C 380 212 404 220 424 238 C 448 260 470 270 496 264 C 528 256 548 234 578 242 C 612 252 632 276 664 278 C 700 280 722 260 756 264 C 792 268 812 290 846 294 C 884 298 906 282 940 286 C 976 290 998 308 1032 310 C 1070 312 1094 298 1128 302 C 1166 306 1188 322 1224 322 C 1264 322 1290 308 1326 312 C 1366 316 1394 330 1430 328 C 1452 326 1470 320 1484 318 L1484 470 L-40 470 Z"
      />

      <!-- 中景山脊 -->
      <path
        class="mh-ridge mh-ridge--mid"
        filter="url(#mh-rough)"
        d="M-40 470 L-40 402 C 10 396 40 384 66 368 C 92 352 108 324 132 304 C 150 288 168 290 184 304 C 204 322 222 330 244 326 C 266 322 282 306 304 308 C 330 310 344 330 368 338 C 396 348 416 338 442 328 C 470 318 490 322 514 334 C 542 348 560 356 588 354 C 618 352 640 338 670 342 C 702 346 722 362 754 366 C 790 370 812 360 844 362 C 878 364 898 376 930 378 C 966 380 988 370 1020 372 C 1056 374 1078 386 1110 386 C 1148 386 1170 376 1204 378 C 1242 380 1266 392 1302 390 C 1340 388 1366 378 1400 380 C 1430 382 1458 390 1484 388 L1484 470 Z"
      />

      <!-- 淡墨坡脚 -->
      <path
        class="mh-ridge mh-ridge--wash"
        d="M-40 470 L-40 436 C 60 428 140 422 220 428 C 300 434 360 442 440 440 C 520 438 580 428 660 432 C 740 436 800 446 880 444 C 960 442 1020 432 1100 436 C 1180 440 1240 448 1320 446 C 1390 444 1440 436 1484 438 L1484 470 Z"
      />

      <!-- 近景坡岸 -->
      <path
        class="mh-ridge mh-ridge--left"
        filter="url(#mh-rough-ink)"
        d="M-40 470 L-40 388 C 6 380 36 368 62 354 C 88 340 106 320 128 322 C 150 324 162 344 172 366 C 182 388 196 408 214 424 C 232 440 248 454 258 470 Z"
      />

      <path
        class="mh-ridge mh-ridge--deep"
        d="M-40 470 L-40 456 C 100 450 240 454 380 458 C 520 462 660 456 800 458 C 940 460 1080 456 1220 458 C 1340 460 1430 458 1484 456 L1484 470 Z"
      />

      <!-- 皴笔 -->
      <g class="mh-texture">
        <path d="M150 336 l -9 -15" />
        <path d="M166 356 l -7 -13" />
        <path d="M206 300 l -5 -12" />
        <path d="M226 316 l -6 -11" />
        <path d="M286 330 l -8 -14" />
        <path d="M330 342 l -6 -12" />
        <path d="M392 344 l -7 -13" />
        <path d="M456 340 l -6 -11" />
        <path d="M520 344 l -7 -12" />
        <path d="M604 356 l -6 -11" />
        <path d="M676 352 l -7 -12" />
        <path d="M760 370 l -6 -11" />
        <path d="M856 372 l -7 -12" />
        <path d="M940 382 l -6 -11" />
        <path d="M1028 380 l -7 -12" />
        <path d="M1120 390 l -6 -11" />
        <path d="M1216 386 l -7 -12" />
        <path d="M1312 394 l -6 -11" />
      </g>

      <g class="mh-contours">
        <path d="M96 356 C 140 336 170 306 206 274 C 236 248 258 216 268 188" />
        <path d="M420 334 C 500 322 560 336 640 342 C 700 346 748 340 800 348" />
        <path d="M840 372 C 940 366 1020 378 1110 382 C 1200 386 1280 380 1360 386" />
      </g>

      <g class="mh-drybrush">
        <path d="M196 452 l 52 -12" />
        <path d="M286 456 l 64 -10" />
        <path d="M420 454 l 58 -10" />
        <path d="M566 458 l 70 -9" />
        <path d="M716 456 l 62 -10" />
        <path d="M862 458 l 74 -9" />
        <path d="M1024 452 l 58 -10" />
        <path d="M1180 456 l 70 -9" />
        <path d="M1330 452 l 52 -9" />
      </g>

      <g class="mh-cloud">
        <path d="M250 232 q 26 -15 52 0 q 26 -15 52 0 q 26 -15 52 0" />
        <path d="M300 242 q 20 11 40 0 q 20 11 40 0" />
        <path d="M760 236 q 20 -12 40 0 q 20 -12 40 0" />
      </g>
    </svg>
  </div>
</template>