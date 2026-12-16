# Evidence for experiment 001

[Protocol and verification](README.md) · [Raw run 1](raw/1.jsonl) · [Run 2](raw/2.jsonl) · [Run 3](raw/3.jsonl)

All 480 recorded answers match the runner’s exhaustive scan. Each condition uses 20 seeds repeated three times. The repetitions share inputs and do not count as independent seeds.

## Values scanned

Savings use the total for the reference policy in the same input group. The final three columns compare sums across repetitions for each seed. Fewer scans indicate less search work.

| Zero present | Policy | Reference | Total | Mean | Saved | Fewer | Equal | More |
|---|---|---|---:|---:|---:|---:|---:|---:|
| No | none | none | 439488 | 7324.8 | 0.0% | 0 | 20 | 0 |
| No | fifo | none | 323008 | 5383.5 | 26.5% | 20 | 0 | 0 |
| No | latest | none | 275840 | 4597.3 | 37.2% | 20 | 0 | 0 |
| No | udp | none | 290880 | 4848.0 | 33.8% | 20 | 0 | 0 |
| No | latest | fifo | 275840 | 4597.3 | 14.6% | 20 | 0 | 0 |
| No | udp | latest | 290880 | 4848.0 | -5.5% | 0 | 4 | 16 |
| Yes | none | none | 397248 | 6620.8 | 0.0% | 0 | 20 | 0 |
| Yes | fifo | none | 201024 | 3350.4 | 49.4% | 20 | 0 | 0 |
| Yes | latest | none | 168768 | 2812.8 | 57.5% | 20 | 0 | 0 |
| Yes | udp | none | 186816 | 3113.6 | 53.0% | 20 | 0 | 0 |
| Yes | latest | fifo | 168768 | 2812.8 | 16.0% | 11 | 9 | 0 |
| Yes | udp | latest | 186816 | 3113.6 | -10.7% | 0 | 13 | 7 |

## Every observation

Each cell lists Scanned for runs 1, 2 and 3. Each number links to its JSON line on GitHub. Negative savings above mean more values scanned than the reference.

### Without zero

| Seed | none | fifo | latest | udp |
|---:|---:|---:|---:|---:|
| 42 | [6656](raw/1.jsonl#L3) / [6656](raw/2.jsonl#L3) / [6656](raw/3.jsonl#L3) | [4608](raw/1.jsonl#L4) / [4608](raw/2.jsonl#L4) / [4608](raw/3.jsonl#L4) | [4032](raw/1.jsonl#L1) / [4032](raw/2.jsonl#L1) / [4032](raw/3.jsonl#L1) | [4032](raw/1.jsonl#L2) / [4032](raw/2.jsonl#L2) / [4032](raw/3.jsonl#L2) |
| 43 | [7552](raw/1.jsonl#L10) / [7552](raw/2.jsonl#L10) / [7552](raw/3.jsonl#L10) | [6272](raw/1.jsonl#L11) / [6272](raw/2.jsonl#L11) / [6272](raw/3.jsonl#L11) | [5248](raw/1.jsonl#L9) / [5248](raw/2.jsonl#L9) / [5248](raw/3.jsonl#L9) | [5376](raw/1.jsonl#L12) / [5376](raw/2.jsonl#L12) / [5376](raw/3.jsonl#L12) |
| 44 | [7872](raw/1.jsonl#L19) / [7872](raw/2.jsonl#L19) / [7872](raw/3.jsonl#L19) | [5824](raw/1.jsonl#L20) / [5824](raw/2.jsonl#L20) / [5824](raw/3.jsonl#L20) | [5248](raw/1.jsonl#L17) / [5248](raw/2.jsonl#L17) / [5248](raw/3.jsonl#L17) | [5440](raw/1.jsonl#L18) / [5440](raw/2.jsonl#L18) / [5440](raw/3.jsonl#L18) |
| 45 | [7360](raw/1.jsonl#L26) / [7360](raw/2.jsonl#L26) / [7360](raw/3.jsonl#L26) | [4992](raw/1.jsonl#L25) / [4992](raw/2.jsonl#L25) / [5056](raw/3.jsonl#L25) | [4288](raw/1.jsonl#L27) / [4288](raw/2.jsonl#L27) / [4288](raw/3.jsonl#L27) | [4352](raw/1.jsonl#L28) / [4352](raw/2.jsonl#L28) / [4352](raw/3.jsonl#L28) |
| 46 | [6720](raw/1.jsonl#L35) / [6720](raw/2.jsonl#L35) / [6720](raw/3.jsonl#L35) | [4480](raw/1.jsonl#L34) / [4480](raw/2.jsonl#L34) / [4480](raw/3.jsonl#L34) | [4096](raw/1.jsonl#L36) / [4096](raw/2.jsonl#L36) / [4096](raw/3.jsonl#L36) | [4096](raw/1.jsonl#L33) / [4096](raw/2.jsonl#L33) / [4096](raw/3.jsonl#L33) |
| 47 | [7488](raw/1.jsonl#L41) / [7488](raw/2.jsonl#L41) / [7488](raw/3.jsonl#L41) | [6336](raw/1.jsonl#L44) / [6336](raw/2.jsonl#L44) / [6336](raw/3.jsonl#L44) | [5248](raw/1.jsonl#L43) / [5248](raw/2.jsonl#L43) / [5248](raw/3.jsonl#L43) | [5568](raw/1.jsonl#L42) / [5568](raw/2.jsonl#L42) / [5568](raw/3.jsonl#L42) |
| 48 | [7744](raw/1.jsonl#L50) / [7744](raw/2.jsonl#L50) / [7744](raw/3.jsonl#L50) | [5824](raw/1.jsonl#L49) / [5824](raw/2.jsonl#L49) / [5824](raw/3.jsonl#L49) | [5120](raw/1.jsonl#L51) / [5120](raw/2.jsonl#L51) / [5120](raw/3.jsonl#L51) | [5184](raw/1.jsonl#L52) / [5184](raw/2.jsonl#L52) / [5184](raw/3.jsonl#L52) |
| 49 | [7552](raw/1.jsonl#L59) / [7552](raw/2.jsonl#L59) / [7552](raw/3.jsonl#L59) | [6144](raw/1.jsonl#L60) / [6144](raw/2.jsonl#L60) / [6144](raw/3.jsonl#L60) | [4864](raw/1.jsonl#L57) / [4864](raw/2.jsonl#L57) / [5184](raw/3.jsonl#L57) | [5120](raw/1.jsonl#L58) / [5120](raw/2.jsonl#L58) / [5120](raw/3.jsonl#L58) |
| 50 | [7104](raw/1.jsonl#L66) / [7104](raw/2.jsonl#L66) / [7104](raw/3.jsonl#L66) | [5504](raw/1.jsonl#L65) / [5504](raw/2.jsonl#L65) / [5504](raw/3.jsonl#L65) | [4480](raw/1.jsonl#L68) / [4480](raw/2.jsonl#L68) / [4480](raw/3.jsonl#L68) | [4608](raw/1.jsonl#L67) / [4608](raw/2.jsonl#L67) / [4608](raw/3.jsonl#L67) |
| 51 | [7040](raw/1.jsonl#L75) / [7040](raw/2.jsonl#L75) / [7040](raw/3.jsonl#L75) | [4160](raw/1.jsonl#L73) / [4160](raw/2.jsonl#L73) / [4160](raw/3.jsonl#L73) | [3520](raw/1.jsonl#L76) / [3520](raw/2.jsonl#L76) / [3520](raw/3.jsonl#L76) | [3584](raw/1.jsonl#L74) / [3584](raw/2.jsonl#L74) / [3584](raw/3.jsonl#L74) |
| 52 | [6720](raw/1.jsonl#L82) / [6720](raw/2.jsonl#L82) / [6720](raw/3.jsonl#L82) | [5568](raw/1.jsonl#L81) / [5568](raw/2.jsonl#L81) / [5568](raw/3.jsonl#L81) | [4800](raw/1.jsonl#L83) / [4800](raw/2.jsonl#L83) / [4800](raw/3.jsonl#L83) | [4864](raw/1.jsonl#L84) / [4864](raw/2.jsonl#L84) / [4864](raw/3.jsonl#L84) |
| 53 | [7040](raw/1.jsonl#L89) / [7040](raw/2.jsonl#L89) / [7040](raw/3.jsonl#L89) | [4928](raw/1.jsonl#L92) / [4928](raw/2.jsonl#L92) / [4928](raw/3.jsonl#L92) | [4288](raw/1.jsonl#L90) / [4288](raw/2.jsonl#L90) / [4288](raw/3.jsonl#L90) | [5312](raw/1.jsonl#L91) / [5312](raw/2.jsonl#L91) / [5312](raw/3.jsonl#L91) |
| 54 | [6784](raw/1.jsonl#L97) / [6784](raw/2.jsonl#L97) / [6784](raw/3.jsonl#L97) | [4544](raw/1.jsonl#L100) / [4544](raw/2.jsonl#L100) / [4544](raw/3.jsonl#L100) | [3776](raw/1.jsonl#L99) / [3776](raw/2.jsonl#L99) / [3776](raw/3.jsonl#L99) | [3776](raw/1.jsonl#L98) / [3776](raw/2.jsonl#L98) / [3776](raw/3.jsonl#L98) |
| 55 | [7168](raw/1.jsonl#L105) / [7168](raw/2.jsonl#L105) / [7168](raw/3.jsonl#L105) | [4736](raw/1.jsonl#L108) / [4736](raw/2.jsonl#L108) / [4736](raw/3.jsonl#L108) | [4160](raw/1.jsonl#L107) / [4160](raw/2.jsonl#L107) / [4160](raw/3.jsonl#L107) | [4224](raw/1.jsonl#L106) / [4224](raw/2.jsonl#L106) / [4224](raw/3.jsonl#L106) |
| 56 | [8000](raw/1.jsonl#L113) / [8000](raw/2.jsonl#L113) / [8000](raw/3.jsonl#L113) | [6080](raw/1.jsonl#L116) / [6080](raw/2.jsonl#L116) / [6080](raw/3.jsonl#L116) | [5440](raw/1.jsonl#L115) / [5440](raw/2.jsonl#L115) / [5440](raw/3.jsonl#L115) | [5760](raw/1.jsonl#L114) / [5760](raw/2.jsonl#L114) / [5760](raw/3.jsonl#L114) |
| 57 | [7744](raw/1.jsonl#L121) / [7744](raw/2.jsonl#L121) / [7744](raw/3.jsonl#L121) | [6208](raw/1.jsonl#L124) / [6208](raw/2.jsonl#L124) / [6208](raw/3.jsonl#L124) | [5056](raw/1.jsonl#L123) / [5056](raw/2.jsonl#L123) / [5056](raw/3.jsonl#L123) | [6208](raw/1.jsonl#L122) / [6208](raw/2.jsonl#L122) / [6208](raw/3.jsonl#L122) |
| 58 | [7552](raw/1.jsonl#L130) / [7552](raw/2.jsonl#L130) / [7552](raw/3.jsonl#L130) | [5696](raw/1.jsonl#L132) / [5696](raw/2.jsonl#L132) / [5696](raw/3.jsonl#L132) | [4800](raw/1.jsonl#L131) / [4800](raw/2.jsonl#L131) / [4800](raw/3.jsonl#L131) | [4928](raw/1.jsonl#L129) / [4928](raw/2.jsonl#L129) / [4928](raw/3.jsonl#L129) |
| 59 | [8064](raw/1.jsonl#L139) / [8064](raw/2.jsonl#L139) / [8064](raw/3.jsonl#L139) | [6336](raw/1.jsonl#L140) / [6336](raw/2.jsonl#L140) / [6336](raw/3.jsonl#L140) | [5120](raw/1.jsonl#L137) / [5120](raw/2.jsonl#L137) / [5120](raw/3.jsonl#L137) | [6144](raw/1.jsonl#L138) / [6144](raw/2.jsonl#L138) / [6144](raw/3.jsonl#L138) |
| 60 | [8000](raw/1.jsonl#L146) / [8000](raw/2.jsonl#L146) / [8000](raw/3.jsonl#L146) | [5376](raw/1.jsonl#L147) / [5376](raw/2.jsonl#L147) / [5376](raw/3.jsonl#L147) | [4608](raw/1.jsonl#L148) / [4608](raw/2.jsonl#L148) / [4608](raw/3.jsonl#L148) | [4736](raw/1.jsonl#L145) / [4736](raw/2.jsonl#L145) / [4736](raw/3.jsonl#L145) |
| 61 | [6336](raw/1.jsonl#L154) / [6336](raw/2.jsonl#L154) / [6336](raw/3.jsonl#L154) | [4032](raw/1.jsonl#L153) / [4032](raw/2.jsonl#L153) / [4032](raw/3.jsonl#L153) | [3648](raw/1.jsonl#L155) / [3648](raw/2.jsonl#L155) / [3648](raw/3.jsonl#L155) | [3648](raw/1.jsonl#L156) / [3648](raw/2.jsonl#L156) / [3648](raw/3.jsonl#L156) |

### With zero

| Seed | none | fifo | latest | udp |
|---:|---:|---:|---:|---:|
| 42 | [5952](raw/1.jsonl#L8) / [5952](raw/2.jsonl#L8) / [5952](raw/3.jsonl#L8) | [2048](raw/1.jsonl#L5) / [2048](raw/2.jsonl#L5) / [2048](raw/3.jsonl#L5) | [2048](raw/1.jsonl#L6) / [2048](raw/2.jsonl#L6) / [2048](raw/3.jsonl#L6) | [2048](raw/1.jsonl#L7) / [2048](raw/2.jsonl#L7) / [2048](raw/3.jsonl#L7) |
| 43 | [6848](raw/1.jsonl#L14) / [6848](raw/2.jsonl#L14) / [6848](raw/3.jsonl#L14) | [4864](raw/1.jsonl#L13) / [4864](raw/2.jsonl#L13) / [4864](raw/3.jsonl#L13) | [3328](raw/1.jsonl#L16) / [3328](raw/2.jsonl#L16) / [3328](raw/3.jsonl#L16) | [3328](raw/1.jsonl#L15) / [3328](raw/2.jsonl#L15) / [3328](raw/3.jsonl#L15) |
| 44 | [7168](raw/1.jsonl#L21) / [7168](raw/2.jsonl#L21) / [7168](raw/3.jsonl#L21) | [3072](raw/1.jsonl#L24) / [3072](raw/2.jsonl#L24) / [3072](raw/3.jsonl#L24) | [3072](raw/1.jsonl#L23) / [3072](raw/2.jsonl#L23) / [3072](raw/3.jsonl#L23) | [3072](raw/1.jsonl#L22) / [3072](raw/2.jsonl#L22) / [3072](raw/3.jsonl#L22) |
| 45 | [6656](raw/1.jsonl#L31) / [6656](raw/2.jsonl#L31) / [6656](raw/3.jsonl#L31) | [2560](raw/1.jsonl#L32) / [2560](raw/2.jsonl#L32) / [2560](raw/3.jsonl#L32) | [2560](raw/1.jsonl#L30) / [2560](raw/2.jsonl#L30) / [2560](raw/3.jsonl#L30) | [2816](raw/1.jsonl#L29) / [2816](raw/2.jsonl#L29) / [2816](raw/3.jsonl#L29) |
| 46 | [6016](raw/1.jsonl#L40) / [6016](raw/2.jsonl#L40) / [6016](raw/3.jsonl#L40) | [2304](raw/1.jsonl#L39) / [2304](raw/2.jsonl#L39) / [2304](raw/3.jsonl#L39) | [2304](raw/1.jsonl#L37) / [2304](raw/2.jsonl#L37) / [2304](raw/3.jsonl#L37) | [2304](raw/1.jsonl#L38) / [2304](raw/2.jsonl#L38) / [2304](raw/3.jsonl#L38) |
| 47 | [6784](raw/1.jsonl#L47) / [6784](raw/2.jsonl#L47) / [6784](raw/3.jsonl#L47) | [5120](raw/1.jsonl#L46) / [5120](raw/2.jsonl#L46) / [5120](raw/3.jsonl#L46) | [3584](raw/1.jsonl#L45) / [3584](raw/2.jsonl#L45) / [3584](raw/3.jsonl#L45) | [4096](raw/1.jsonl#L48) / [4096](raw/2.jsonl#L48) / [4096](raw/3.jsonl#L48) |
| 48 | [7040](raw/1.jsonl#L53) / [7040](raw/2.jsonl#L53) / [7040](raw/3.jsonl#L53) | [3072](raw/1.jsonl#L54) / [3072](raw/2.jsonl#L54) / [3072](raw/3.jsonl#L54) | [3072](raw/1.jsonl#L56) / [3072](raw/2.jsonl#L56) / [3072](raw/3.jsonl#L56) | [3072](raw/1.jsonl#L55) / [3072](raw/2.jsonl#L55) / [3072](raw/3.jsonl#L55) |
| 49 | [6848](raw/1.jsonl#L61) / [6848](raw/2.jsonl#L61) / [6848](raw/3.jsonl#L61) | [4608](raw/1.jsonl#L62) / [4608](raw/2.jsonl#L62) / [4608](raw/3.jsonl#L62) | [3328](raw/1.jsonl#L64) / [3328](raw/2.jsonl#L64) / [3328](raw/3.jsonl#L64) | [3328](raw/1.jsonl#L63) / [3328](raw/2.jsonl#L63) / [3328](raw/3.jsonl#L63) |
| 50 | [6400](raw/1.jsonl#L72) / [6400](raw/2.jsonl#L72) / [6400](raw/3.jsonl#L72) | [4096](raw/1.jsonl#L70) / [4096](raw/2.jsonl#L70) / [4096](raw/3.jsonl#L70) | [3072](raw/1.jsonl#L71) / [3072](raw/2.jsonl#L71) / [3072](raw/3.jsonl#L71) | [3072](raw/1.jsonl#L69) / [3072](raw/2.jsonl#L69) / [3072](raw/3.jsonl#L69) |
| 51 | [6336](raw/1.jsonl#L79) / [6336](raw/2.jsonl#L79) / [6336](raw/3.jsonl#L79) | [1792](raw/1.jsonl#L80) / [1792](raw/2.jsonl#L80) / [1792](raw/3.jsonl#L80) | [1792](raw/1.jsonl#L78) / [1792](raw/2.jsonl#L78) / [1792](raw/3.jsonl#L78) | [1792](raw/1.jsonl#L77) / [1792](raw/2.jsonl#L77) / [1792](raw/3.jsonl#L77) |
| 52 | [6016](raw/1.jsonl#L87) / [6016](raw/2.jsonl#L87) / [6016](raw/3.jsonl#L87) | [4608](raw/1.jsonl#L85) / [4608](raw/2.jsonl#L85) / [4608](raw/3.jsonl#L85) | [3520](raw/1.jsonl#L88) / [3520](raw/2.jsonl#L88) / [3520](raw/3.jsonl#L88) | [3584](raw/1.jsonl#L86) / [3584](raw/2.jsonl#L86) / [3584](raw/3.jsonl#L86) |
| 53 | [6336](raw/1.jsonl#L95) / [6336](raw/2.jsonl#L95) / [6336](raw/3.jsonl#L95) | [2816](raw/1.jsonl#L94) / [2816](raw/2.jsonl#L94) / [2816](raw/3.jsonl#L94) | [2560](raw/1.jsonl#L93) / [2560](raw/2.jsonl#L93) / [2560](raw/3.jsonl#L93) | [3840](raw/1.jsonl#L96) / [3840](raw/2.jsonl#L96) / [3840](raw/3.jsonl#L96) |
| 54 | [6080](raw/1.jsonl#L102) / [6080](raw/2.jsonl#L102) / [6080](raw/3.jsonl#L102) | [2560](raw/1.jsonl#L103) / [2560](raw/2.jsonl#L103) / [2560](raw/3.jsonl#L103) | [2304](raw/1.jsonl#L104) / [2304](raw/2.jsonl#L104) / [2304](raw/3.jsonl#L104) | [2304](raw/1.jsonl#L101) / [2304](raw/2.jsonl#L101) / [2304](raw/3.jsonl#L101) |
| 55 | [6464](raw/1.jsonl#L111) / [6464](raw/2.jsonl#L111) / [6464](raw/3.jsonl#L111) | [2304](raw/1.jsonl#L110) / [2304](raw/2.jsonl#L110) / [2304](raw/3.jsonl#L110) | [2304](raw/1.jsonl#L109) / [2304](raw/2.jsonl#L109) / [2304](raw/3.jsonl#L109) | [2304](raw/1.jsonl#L112) / [2304](raw/2.jsonl#L112) / [2304](raw/3.jsonl#L112) |
| 56 | [7296](raw/1.jsonl#L120) / [7296](raw/2.jsonl#L120) / [7296](raw/3.jsonl#L120) | [3328](raw/1.jsonl#L118) / [3328](raw/2.jsonl#L118) / [3328](raw/3.jsonl#L118) | [3328](raw/1.jsonl#L117) / [3328](raw/2.jsonl#L117) / [3328](raw/3.jsonl#L117) | [3840](raw/1.jsonl#L119) / [3840](raw/2.jsonl#L119) / [3840](raw/3.jsonl#L119) |
| 57 | [7040](raw/1.jsonl#L128) / [7040](raw/2.jsonl#L128) / [7040](raw/3.jsonl#L128) | [5056](raw/1.jsonl#L126) / [5056](raw/2.jsonl#L126) / [5056](raw/3.jsonl#L126) | [3072](raw/1.jsonl#L127) / [3072](raw/2.jsonl#L127) / [3072](raw/3.jsonl#L127) | [5184](raw/1.jsonl#L125) / [5184](raw/2.jsonl#L125) / [5184](raw/3.jsonl#L125) |
| 58 | [6848](raw/1.jsonl#L135) / [6848](raw/2.jsonl#L135) / [6848](raw/3.jsonl#L135) | [3584](raw/1.jsonl#L134) / [3584](raw/2.jsonl#L134) / [3584](raw/3.jsonl#L134) | [3072](raw/1.jsonl#L136) / [3072](raw/2.jsonl#L136) / [3072](raw/3.jsonl#L136) | [3072](raw/1.jsonl#L133) / [3072](raw/2.jsonl#L133) / [3072](raw/3.jsonl#L133) |
| 59 | [7360](raw/1.jsonl#L142) / [7360](raw/2.jsonl#L142) / [7360](raw/3.jsonl#L142) | [3840](raw/1.jsonl#L143) / [3840](raw/2.jsonl#L143) / [3840](raw/3.jsonl#L143) | [3072](raw/1.jsonl#L141) / [3072](raw/2.jsonl#L141) / [3072](raw/3.jsonl#L141) | [4352](raw/1.jsonl#L144) / [4352](raw/2.jsonl#L144) / [4352](raw/3.jsonl#L144) |
| 60 | [7296](raw/1.jsonl#L151) / [7296](raw/2.jsonl#L151) / [7296](raw/3.jsonl#L151) | [3072](raw/1.jsonl#L149) / [3072](raw/2.jsonl#L149) / [3072](raw/3.jsonl#L149) | [2560](raw/1.jsonl#L152) / [2560](raw/2.jsonl#L152) / [2560](raw/3.jsonl#L152) | [2560](raw/1.jsonl#L150) / [2560](raw/2.jsonl#L150) / [2560](raw/3.jsonl#L150) |
| 61 | [5632](raw/1.jsonl#L160) / [5632](raw/2.jsonl#L160) / [5632](raw/3.jsonl#L160) | [2304](raw/1.jsonl#L158) / [2304](raw/2.jsonl#L158) / [2304](raw/3.jsonl#L158) | [2304](raw/1.jsonl#L157) / [2304](raw/2.jsonl#L157) / [2304](raw/3.jsonl#L157) | [2304](raw/1.jsonl#L159) / [2304](raw/2.jsonl#L159) / [2304](raw/3.jsonl#L159) |
