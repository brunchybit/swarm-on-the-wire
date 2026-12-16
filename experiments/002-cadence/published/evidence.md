# Evidence for experiment 002

[Protocol](README.md) · [Manifest](manifest.json) · 864 correct searches across 24 seeds

## Primary comparison

Moving from every round to every third round changed the saving from replacing queued updates by **730.7 values per search** (paired 95% bootstrap interval 616.0 to 840.0). The decision for the prespecified 64-value threshold was **supported**.

Positive savings mean FIFO scanned more. Each row averages 72 searches per policy. Replacements count recipient updates per latest-only search. The last columns count seeds by whether latest-only scanned fewer, equal or more values across three repeats.

| Every (rounds) | FIFO | Latest | Saved | Replacements | Fewer | Equal | More |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 4058.7 | 4058.7 | 0.0 | 0.0 | 0 | 24 | 0 |
| 2 | 4717.3 | 4192.0 | 525.3 | 33.3 | 24 | 0 | 0 |
| 3 | 5029.3 | 4298.7 | 730.7 | 45.5 | 24 | 0 | 0 |
| 5 | 5306.7 | 4522.7 | 784.0 | 54.5 | 24 | 0 | 0 |
| 10 | 5568.0 | 5112.0 | 456.0 | 61.0 | 24 | 0 | 0 |
| 20 | 5634.7 | 5522.7 | 112.0 | 66.7 | 14 | 10 | 0 |

## Every observation

Each count links to its raw row. Repetitions appear in order.

### Interval 1

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [3264](raw/1.jsonl#L12) / [3264](raw/2.jsonl#L2) / [3264](raw/3.jsonl#L8) | [3264](raw/1.jsonl#L4) / [3264](raw/2.jsonl#L4) / [3264](raw/3.jsonl#L12) | 0.0 |
| 1002 | [3648](raw/1.jsonl#L23) / [3648](raw/2.jsonl#L21) / [3648](raw/3.jsonl#L18) | [3648](raw/1.jsonl#L22) / [3648](raw/2.jsonl#L22) / [3648](raw/3.jsonl#L14) | 0.0 |
| 1003 | [3392](raw/1.jsonl#L34) / [3392](raw/2.jsonl#L33) / [3392](raw/3.jsonl#L32) | [3392](raw/1.jsonl#L29) / [3392](raw/2.jsonl#L35) / [3392](raw/3.jsonl#L31) | 0.0 |
| 1004 | [4736](raw/1.jsonl#L38) / [4736](raw/2.jsonl#L42) / [4736](raw/3.jsonl#L48) | [4736](raw/1.jsonl#L48) / [4736](raw/2.jsonl#L48) / [4736](raw/3.jsonl#L42) | 0.0 |
| 1005 | [4352](raw/1.jsonl#L50) / [4352](raw/2.jsonl#L57) / [4352](raw/3.jsonl#L49) | [4352](raw/1.jsonl#L56) / [4352](raw/2.jsonl#L59) / [4352](raw/3.jsonl#L54) | 0.0 |
| 1006 | [4224](raw/1.jsonl#L61) / [4224](raw/2.jsonl#L64) / [4224](raw/3.jsonl#L72) | [4224](raw/1.jsonl#L62) / [4224](raw/2.jsonl#L63) / [4224](raw/3.jsonl#L71) | 0.0 |
| 1007 | [4544](raw/1.jsonl#L78) / [4544](raw/2.jsonl#L79) / [4544](raw/3.jsonl#L84) | [4544](raw/1.jsonl#L80) / [4544](raw/2.jsonl#L73) / [4544](raw/3.jsonl#L82) | 0.0 |
| 1008 | [4416](raw/1.jsonl#L88) / [4416](raw/2.jsonl#L96) / [4416](raw/3.jsonl#L92) | [4416](raw/1.jsonl#L90) / [4416](raw/2.jsonl#L90) / [4416](raw/3.jsonl#L94) | 0.0 |
| 1009 | [3648](raw/1.jsonl#L103) / [3648](raw/2.jsonl#L105) / [3648](raw/3.jsonl#L101) | [3648](raw/1.jsonl#L97) / [3648](raw/2.jsonl#L103) / [3648](raw/3.jsonl#L108) | 0.0 |
| 1010 | [4288](raw/1.jsonl#L117) / [4288](raw/2.jsonl#L109) / [4288](raw/3.jsonl#L116) | [4288](raw/1.jsonl#L112) / [4288](raw/2.jsonl#L114) / [4288](raw/3.jsonl#L110) | 0.0 |
| 1011 | [4352](raw/1.jsonl#L121) / [4352](raw/2.jsonl#L128) / [4352](raw/3.jsonl#L121) | [4352](raw/1.jsonl#L129) / [4352](raw/2.jsonl#L129) / [4352](raw/3.jsonl#L130) | 0.0 |
| 1012 | [4928](raw/1.jsonl#L144) / [4928](raw/2.jsonl#L138) / [4928](raw/3.jsonl#L134) | [4928](raw/1.jsonl#L142) / [4928](raw/2.jsonl#L135) / [4928](raw/3.jsonl#L143) | 0.0 |
| 1013 | [3712](raw/1.jsonl#L154) / [3712](raw/2.jsonl#L154) / [3712](raw/3.jsonl#L148) | [3712](raw/1.jsonl#L152) / [3712](raw/2.jsonl#L151) / [3712](raw/3.jsonl#L146) | 0.0 |
| 1014 | [3712](raw/1.jsonl#L165) / [3712](raw/2.jsonl#L163) / [3712](raw/3.jsonl#L167) | [3712](raw/1.jsonl#L162) / [3712](raw/2.jsonl#L157) / [3712](raw/3.jsonl#L164) | 0.0 |
| 1015 | [4160](raw/1.jsonl#L174) / [4160](raw/2.jsonl#L174) / [4160](raw/3.jsonl#L177) | [4160](raw/1.jsonl#L169) / [4160](raw/2.jsonl#L180) / [4160](raw/3.jsonl#L173) | 0.0 |
| 1016 | [4032](raw/1.jsonl#L190) / [4032](raw/2.jsonl#L189) / [4032](raw/3.jsonl#L185) | [4032](raw/1.jsonl#L182) / [4032](raw/2.jsonl#L191) / [4032](raw/3.jsonl#L190) | 0.0 |
| 1017 | [4416](raw/1.jsonl#L204) / [4416](raw/2.jsonl#L194) / [4416](raw/3.jsonl#L202) | [4416](raw/1.jsonl#L200) / [4416](raw/2.jsonl#L203) / [4416](raw/3.jsonl#L193) | 0.0 |
| 1018 | [4096](raw/1.jsonl#L215) / [4096](raw/2.jsonl#L205) / [4096](raw/3.jsonl#L213) | [4096](raw/1.jsonl#L209) / [4096](raw/2.jsonl#L209) / [4096](raw/3.jsonl#L208) | 0.0 |
| 1019 | [3840](raw/1.jsonl#L226) / [3840](raw/2.jsonl#L220) / [3840](raw/3.jsonl#L218) | [3840](raw/1.jsonl#L227) / [3840](raw/2.jsonl#L227) / [3840](raw/3.jsonl#L219) | 0.0 |
| 1020 | [4672](raw/1.jsonl#L239) / [4672](raw/2.jsonl#L234) / [4672](raw/3.jsonl#L231) | [4672](raw/1.jsonl#L233) / [4672](raw/2.jsonl#L233) / [4672](raw/3.jsonl#L234) | 0.0 |
| 1021 | [4288](raw/1.jsonl#L243) / [4288](raw/2.jsonl#L249) / [4288](raw/3.jsonl#L252) | [4288](raw/1.jsonl#L247) / [4288](raw/2.jsonl#L252) / [4288](raw/3.jsonl#L250) | 0.0 |
| 1022 | [3328](raw/1.jsonl#L262) / [3328](raw/2.jsonl#L257) / [3328](raw/3.jsonl#L262) | [3328](raw/1.jsonl#L258) / [3328](raw/2.jsonl#L256) / [3328](raw/3.jsonl#L258) | 0.0 |
| 1023 | [3456](raw/1.jsonl#L265) / [3456](raw/2.jsonl#L274) / [3456](raw/3.jsonl#L276) | [3456](raw/1.jsonl#L267) / [3456](raw/2.jsonl#L265) / [3456](raw/3.jsonl#L275) | 0.0 |
| 1024 | [3904](raw/1.jsonl#L287) / [3904](raw/2.jsonl#L281) / [3904](raw/3.jsonl#L281) | [3904](raw/1.jsonl#L282) / [3904](raw/2.jsonl#L287) / [3904](raw/3.jsonl#L283) | 0.0 |

### Interval 2

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [3776](raw/1.jsonl#L1) / [3776](raw/2.jsonl#L10) / [3776](raw/3.jsonl#L2) | [3264](raw/1.jsonl#L11) / [3264](raw/2.jsonl#L6) / [3264](raw/3.jsonl#L6) | 512.0 |
| 1002 | [4224](raw/1.jsonl#L13) / [4224](raw/2.jsonl#L16) / [4224](raw/3.jsonl#L21) | [3776](raw/1.jsonl#L16) / [3776](raw/2.jsonl#L18) / [3776](raw/3.jsonl#L15) | 448.0 |
| 1003 | [3648](raw/1.jsonl#L25) / [3648](raw/2.jsonl#L29) / [3648](raw/3.jsonl#L30) | [3392](raw/1.jsonl#L36) / [3392](raw/2.jsonl#L27) / [3392](raw/3.jsonl#L33) | 256.0 |
| 1004 | [5312](raw/1.jsonl#L37) / [5312](raw/2.jsonl#L39) / [5312](raw/3.jsonl#L44) | [4736](raw/1.jsonl#L43) / [4736](raw/2.jsonl#L37) / [4736](raw/3.jsonl#L41) | 576.0 |
| 1005 | [4928](raw/1.jsonl#L51) / [4928](raw/2.jsonl#L50) / [4928](raw/3.jsonl#L50) | [4608](raw/1.jsonl#L59) / [4608](raw/2.jsonl#L55) / [4608](raw/3.jsonl#L55) | 320.0 |
| 1006 | [4800](raw/1.jsonl#L71) / [4800](raw/2.jsonl#L67) / [4800](raw/3.jsonl#L65) | [4352](raw/1.jsonl#L68) / [4352](raw/2.jsonl#L62) / [4352](raw/3.jsonl#L63) | 448.0 |
| 1007 | [5312](raw/1.jsonl#L75) / [5312](raw/2.jsonl#L78) / [5312](raw/3.jsonl#L79) | [4608](raw/1.jsonl#L77) / [4608](raw/2.jsonl#L84) / [4608](raw/3.jsonl#L78) | 704.0 |
| 1008 | [5248](raw/1.jsonl#L93) / [5248](raw/2.jsonl#L94) / [5248](raw/3.jsonl#L89) | [4608](raw/1.jsonl#L96) / [4608](raw/2.jsonl#L86) / [4608](raw/3.jsonl#L91) | 640.0 |
| 1009 | [3968](raw/1.jsonl#L102) / [3968](raw/2.jsonl#L100) / [3968](raw/3.jsonl#L106) | [3712](raw/1.jsonl#L108) / [3712](raw/2.jsonl#L107) / [3712](raw/3.jsonl#L97) | 256.0 |
| 1010 | [5248](raw/1.jsonl#L119) / [5248](raw/2.jsonl#L116) / [5248](raw/3.jsonl#L112) | [4480](raw/1.jsonl#L120) / [4480](raw/2.jsonl#L112) / [4480](raw/3.jsonl#L111) | 768.0 |
| 1011 | [5056](raw/1.jsonl#L122) / [5056](raw/2.jsonl#L126) / [5056](raw/3.jsonl#L125) | [4672](raw/1.jsonl#L126) / [4672](raw/2.jsonl#L131) / [4672](raw/3.jsonl#L124) | 384.0 |
| 1012 | [5696](raw/1.jsonl#L143) / [5696](raw/2.jsonl#L141) / [5696](raw/3.jsonl#L144) | [4992](raw/1.jsonl#L137) / [4992](raw/2.jsonl#L133) / [4992](raw/3.jsonl#L141) | 704.0 |
| 1013 | [4480](raw/1.jsonl#L155) / [4480](raw/2.jsonl#L150) / [4480](raw/3.jsonl#L145) | [3968](raw/1.jsonl#L151) / [3968](raw/2.jsonl#L153) / [3968](raw/3.jsonl#L149) | 512.0 |
| 1014 | [4352](raw/1.jsonl#L167) / [4352](raw/2.jsonl#L161) / [4352](raw/3.jsonl#L160) | [4032](raw/1.jsonl#L158) / [4032](raw/2.jsonl#L158) / [4032](raw/3.jsonl#L166) | 320.0 |
| 1015 | [5440](raw/1.jsonl#L178) / [5440](raw/2.jsonl#L176) / [5440](raw/3.jsonl#L174) | [4480](raw/1.jsonl#L175) / [4480](raw/2.jsonl#L171) / [4480](raw/3.jsonl#L176) | 960.0 |
| 1016 | [4736](raw/1.jsonl#L183) / [4736](raw/2.jsonl#L188) / [4736](raw/3.jsonl#L181) | [4160](raw/1.jsonl#L191) / [4160](raw/2.jsonl#L190) / [4160](raw/3.jsonl#L182) | 576.0 |
| 1017 | [4864](raw/1.jsonl#L195) / [4864](raw/2.jsonl#L202) / [4864](raw/3.jsonl#L198) | [4608](raw/1.jsonl#L197) / [4608](raw/2.jsonl#L199) / [4608](raw/3.jsonl#L200) | 256.0 |
| 1018 | [4928](raw/1.jsonl#L206) / [4928](raw/2.jsonl#L215) / [4928](raw/3.jsonl#L211) | [4096](raw/1.jsonl#L214) / [4096](raw/2.jsonl#L213) / [4096](raw/3.jsonl#L216) | 832.0 |
| 1019 | [4672](raw/1.jsonl#L225) / [4672](raw/2.jsonl#L219) / [4672](raw/3.jsonl#L227) | [3840](raw/1.jsonl#L224) / [3840](raw/2.jsonl#L222) / [3840](raw/3.jsonl#L225) | 832.0 |
| 1020 | [5184](raw/1.jsonl#L229) / [5184](raw/2.jsonl#L229) / [5184](raw/3.jsonl#L239) | [4672](raw/1.jsonl#L234) / [4672](raw/2.jsonl#L231) / [4672](raw/3.jsonl#L236) | 512.0 |
| 1021 | [4736](raw/1.jsonl#L251) / [4736](raw/2.jsonl#L241) / [4736](raw/3.jsonl#L251) | [4288](raw/1.jsonl#L244) / [4288](raw/2.jsonl#L243) / [4288](raw/3.jsonl#L247) | 448.0 |
| 1022 | [3904](raw/1.jsonl#L253) / [3904](raw/2.jsonl#L255) / [3904](raw/3.jsonl#L259) | [3520](raw/1.jsonl#L261) / [3520](raw/2.jsonl#L264) / [3520](raw/3.jsonl#L260) | 384.0 |
| 1023 | [4032](raw/1.jsonl#L269) / [4032](raw/2.jsonl#L271) / [4032](raw/3.jsonl#L274) | [3648](raw/1.jsonl#L273) / [3648](raw/2.jsonl#L266) / [3648](raw/3.jsonl#L271) | 384.0 |
| 1024 | [4672](raw/1.jsonl#L278) / [4672](raw/2.jsonl#L284) / [4672](raw/3.jsonl#L285) | [4096](raw/1.jsonl#L284) / [4096](raw/2.jsonl#L280) / [4096](raw/3.jsonl#L288) | 576.0 |

### Interval 3

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [4096](raw/1.jsonl#L3) / [4096](raw/2.jsonl#L9) / [4096](raw/3.jsonl#L7) | [3328](raw/1.jsonl#L8) / [3328](raw/2.jsonl#L5) / [3328](raw/3.jsonl#L4) | 768.0 |
| 1002 | [4544](raw/1.jsonl#L20) / [4544](raw/2.jsonl#L23) / [4544](raw/3.jsonl#L24) | [4160](raw/1.jsonl#L24) / [4160](raw/2.jsonl#L24) / [4160](raw/3.jsonl#L19) | 384.0 |
| 1003 | [3712](raw/1.jsonl#L32) / [3712](raw/2.jsonl#L30) / [3712](raw/3.jsonl#L34) | [3392](raw/1.jsonl#L33) / [3392](raw/2.jsonl#L25) / [3392](raw/3.jsonl#L28) | 320.0 |
| 1004 | [5568](raw/1.jsonl#L45) / [5568](raw/2.jsonl#L38) / [5568](raw/3.jsonl#L47) | [4928](raw/1.jsonl#L42) / [4928](raw/2.jsonl#L40) / [4928](raw/3.jsonl#L45) | 640.0 |
| 1005 | [5376](raw/1.jsonl#L55) / [5376](raw/2.jsonl#L49) / [5376](raw/3.jsonl#L52) | [4480](raw/1.jsonl#L52) / [4480](raw/2.jsonl#L54) / [4480](raw/3.jsonl#L57) | 896.0 |
| 1006 | [4992](raw/1.jsonl#L69) / [4992](raw/2.jsonl#L66) / [4992](raw/3.jsonl#L61) | [4480](raw/1.jsonl#L72) / [4480](raw/2.jsonl#L72) / [4480](raw/3.jsonl#L69) | 512.0 |
| 1007 | [5568](raw/1.jsonl#L83) / [5568](raw/2.jsonl#L82) / [5568](raw/3.jsonl#L73) | [4864](raw/1.jsonl#L81) / [4864](raw/2.jsonl#L77) / [4864](raw/3.jsonl#L80) | 704.0 |
| 1008 | [5696](raw/1.jsonl#L86) / [5696](raw/2.jsonl#L89) / [5696](raw/3.jsonl#L93) | [4480](raw/1.jsonl#L92) / [4480](raw/2.jsonl#L85) / [4480](raw/3.jsonl#L85) | 1216.0 |
| 1009 | [4352](raw/1.jsonl#L98) / [4352](raw/2.jsonl#L98) / [4352](raw/3.jsonl#L102) | [3712](raw/1.jsonl#L104) / [3712](raw/2.jsonl#L108) / [3712](raw/3.jsonl#L104) | 640.0 |
| 1010 | [5760](raw/1.jsonl#L116) / [5760](raw/2.jsonl#L119) / [5760](raw/3.jsonl#L115) | [4864](raw/1.jsonl#L111) / [4864](raw/2.jsonl#L113) / [4864](raw/3.jsonl#L119) | 896.0 |
| 1011 | [5248](raw/1.jsonl#L124) / [5248](raw/2.jsonl#L121) / [5248](raw/3.jsonl#L127) | [4928](raw/1.jsonl#L127) / [4928](raw/2.jsonl#L125) / [4928](raw/3.jsonl#L123) | 320.0 |
| 1012 | [5888](raw/1.jsonl#L139) / [5888](raw/2.jsonl#L142) / [5888](raw/3.jsonl#L135) | [4992](raw/1.jsonl#L135) / [4992](raw/2.jsonl#L134) / [4992](raw/3.jsonl#L138) | 896.0 |
| 1013 | [4736](raw/1.jsonl#L145) / [4736](raw/2.jsonl#L152) / [4736](raw/3.jsonl#L154) | [4288](raw/1.jsonl#L148) / [4288](raw/2.jsonl#L145) / [4288](raw/3.jsonl#L150) | 448.0 |
| 1014 | [4480](raw/1.jsonl#L164) / [4480](raw/2.jsonl#L164) / [4480](raw/3.jsonl#L162) | [4096](raw/1.jsonl#L166) / [4096](raw/2.jsonl#L162) / [4096](raw/3.jsonl#L165) | 384.0 |
| 1015 | [6080](raw/1.jsonl#L172) / [6080](raw/2.jsonl#L175) / [6080](raw/3.jsonl#L175) | [4800](raw/1.jsonl#L180) / [4800](raw/2.jsonl#L172) / [4800](raw/3.jsonl#L171) | 1280.0 |
| 1016 | [5056](raw/1.jsonl#L181) / [5056](raw/2.jsonl#L183) / [5056](raw/3.jsonl#L192) | [4032](raw/1.jsonl#L187) / [4032](raw/2.jsonl#L192) / [4032](raw/3.jsonl#L191) | 1024.0 |
| 1017 | [5312](raw/1.jsonl#L202) / [5312](raw/2.jsonl#L197) / [5312](raw/3.jsonl#L194) | [4480](raw/1.jsonl#L201) / [4480](raw/2.jsonl#L195) / [4480](raw/3.jsonl#L201) | 832.0 |
| 1018 | [5376](raw/1.jsonl#L207) / [5376](raw/2.jsonl#L212) / [5376](raw/3.jsonl#L206) | [4288](raw/1.jsonl#L212) / [4288](raw/2.jsonl#L207) / [4288](raw/3.jsonl#L209) | 1088.0 |
| 1019 | [5056](raw/1.jsonl#L219) / [5056](raw/2.jsonl#L228) / [5056](raw/3.jsonl#L224) | [4096](raw/1.jsonl#L218) / [4096](raw/2.jsonl#L223) / [4096](raw/3.jsonl#L221) | 960.0 |
| 1020 | [5440](raw/1.jsonl#L240) / [5440](raw/2.jsonl#L240) / [5440](raw/3.jsonl#L232) | [4672](raw/1.jsonl#L230) / [4672](raw/2.jsonl#L232) / [4672](raw/3.jsonl#L230) | 768.0 |
| 1021 | [4800](raw/1.jsonl#L242) / [4800](raw/2.jsonl#L242) / [4800](raw/3.jsonl#L244) | [4352](raw/1.jsonl#L241) / [4352](raw/2.jsonl#L246) / [4352](raw/3.jsonl#L245) | 448.0 |
| 1022 | [4416](raw/1.jsonl#L256) / [4416](raw/2.jsonl#L262) / [4416](raw/3.jsonl#L264) | [3520](raw/1.jsonl#L263) / [3520](raw/2.jsonl#L263) / [3520](raw/3.jsonl#L253) | 896.0 |
| 1023 | [4288](raw/1.jsonl#L275) / [4288](raw/2.jsonl#L272) / [4288](raw/3.jsonl#L266) | [3904](raw/1.jsonl#L270) / [3904](raw/2.jsonl#L275) / [3904](raw/3.jsonl#L269) | 384.0 |
| 1024 | [4864](raw/1.jsonl#L280) / [4864](raw/2.jsonl#L279) / [4864](raw/3.jsonl#L287) | [4032](raw/1.jsonl#L283) / [4032](raw/2.jsonl#L285) / [4032](raw/3.jsonl#L278) | 832.0 |

### Interval 5

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [4288](raw/1.jsonl#L6) / [4288](raw/2.jsonl#L8) / [4288](raw/3.jsonl#L9) | [3456](raw/1.jsonl#L2) / [3456](raw/2.jsonl#L12) / [3456](raw/3.jsonl#L1) | 832.0 |
| 1002 | [4928](raw/1.jsonl#L14) / [4928](raw/2.jsonl#L13) / [4928](raw/3.jsonl#L22) | [4608](raw/1.jsonl#L21) / [4608](raw/2.jsonl#L20) / [4608](raw/3.jsonl#L23) | 320.0 |
| 1003 | [3776](raw/1.jsonl#L35) / [3776](raw/2.jsonl#L32) / [3776](raw/3.jsonl#L35) | [3456](raw/1.jsonl#L26) / [3456](raw/2.jsonl#L28) / [3456](raw/3.jsonl#L29) | 320.0 |
| 1004 | [5824](raw/1.jsonl#L40) / [5824](raw/2.jsonl#L46) / [5824](raw/3.jsonl#L43) | [5120](raw/1.jsonl#L47) / [5120](raw/2.jsonl#L47) / [5120](raw/3.jsonl#L46) | 704.0 |
| 1005 | [5824](raw/1.jsonl#L53) / [5824](raw/2.jsonl#L56) / [5824](raw/3.jsonl#L60) | [4864](raw/1.jsonl#L49) / [4864](raw/2.jsonl#L53) / [4864](raw/3.jsonl#L53) | 960.0 |
| 1006 | [5184](raw/1.jsonl#L65) / [5184](raw/2.jsonl#L70) / [5184](raw/3.jsonl#L70) | [4992](raw/1.jsonl#L67) / [4992](raw/2.jsonl#L65) / [4992](raw/3.jsonl#L62) | 192.0 |
| 1007 | [5824](raw/1.jsonl#L79) / [5824](raw/2.jsonl#L83) / [5824](raw/3.jsonl#L77) | [5056](raw/1.jsonl#L84) / [5056](raw/2.jsonl#L74) / [5056](raw/3.jsonl#L81) | 768.0 |
| 1008 | [6208](raw/1.jsonl#L89) / [6208](raw/2.jsonl#L88) / [6208](raw/3.jsonl#L88) | [4480](raw/1.jsonl#L94) / [4480](raw/2.jsonl#L92) / [4480](raw/3.jsonl#L96) | 1728.0 |
| 1009 | [4608](raw/1.jsonl#L99) / [4608](raw/2.jsonl#L104) / [4608](raw/3.jsonl#L103) | [3968](raw/1.jsonl#L105) / [3968](raw/2.jsonl#L99) / [3968](raw/3.jsonl#L107) | 640.0 |
| 1010 | [6272](raw/1.jsonl#L110) / [6272](raw/2.jsonl#L111) / [6272](raw/3.jsonl#L109) | [4800](raw/1.jsonl#L115) / [4800](raw/2.jsonl#L110) / [4800](raw/3.jsonl#L120) | 1472.0 |
| 1011 | [5568](raw/1.jsonl#L130) / [5568](raw/2.jsonl#L124) / [5568](raw/3.jsonl#L122) | [5120](raw/1.jsonl#L123) / [5120](raw/2.jsonl#L132) / [5120](raw/3.jsonl#L132) | 448.0 |
| 1012 | [6016](raw/1.jsonl#L141) / [6016](raw/2.jsonl#L137) / [6016](raw/3.jsonl#L139) | [5184](raw/1.jsonl#L136) / [5184](raw/2.jsonl#L140) / [5184](raw/3.jsonl#L140) | 832.0 |
| 1013 | [4864](raw/1.jsonl#L156) / [4864](raw/2.jsonl#L147) / [4864](raw/3.jsonl#L147) | [4736](raw/1.jsonl#L150) / [4736](raw/2.jsonl#L156) / [4736](raw/3.jsonl#L156) | 128.0 |
| 1014 | [4800](raw/1.jsonl#L159) / [4800](raw/2.jsonl#L168) / [4800](raw/3.jsonl#L159) | [4160](raw/1.jsonl#L161) / [4160](raw/2.jsonl#L167) / [4160](raw/3.jsonl#L168) | 640.0 |
| 1015 | [6464](raw/1.jsonl#L171) / [6464](raw/2.jsonl#L178) / [6464](raw/3.jsonl#L178) | [4736](raw/1.jsonl#L177) / [4736](raw/2.jsonl#L170) / [4736](raw/3.jsonl#L169) | 1728.0 |
| 1016 | [5248](raw/1.jsonl#L188) / [5248](raw/2.jsonl#L184) / [5248](raw/3.jsonl#L186) | [4480](raw/1.jsonl#L192) / [4480](raw/2.jsonl#L185) / [4480](raw/3.jsonl#L183) | 768.0 |
| 1017 | [5440](raw/1.jsonl#L194) / [5440](raw/2.jsonl#L201) / [5440](raw/3.jsonl#L203) | [4736](raw/1.jsonl#L199) / [4736](raw/2.jsonl#L193) / [4736](raw/3.jsonl#L195) | 704.0 |
| 1018 | [5888](raw/1.jsonl#L205) / [5888](raw/2.jsonl#L210) / [5888](raw/3.jsonl#L205) | [4672](raw/1.jsonl#L213) / [4672](raw/2.jsonl#L214) / [4672](raw/3.jsonl#L214) | 1216.0 |
| 1019 | [5248](raw/1.jsonl#L223) / [5248](raw/2.jsonl#L225) / [5248](raw/3.jsonl#L226) | [4480](raw/1.jsonl#L228) / [4480](raw/2.jsonl#L218) / [4480](raw/3.jsonl#L228) | 768.0 |
| 1020 | [5440](raw/1.jsonl#L238) / [5440](raw/2.jsonl#L239) / [5440](raw/3.jsonl#L235) | [4800](raw/1.jsonl#L236) / [4800](raw/2.jsonl#L230) / [4800](raw/3.jsonl#L237) | 640.0 |
| 1021 | [4864](raw/1.jsonl#L245) / [4864](raw/2.jsonl#L247) / [4864](raw/3.jsonl#L243) | [4416](raw/1.jsonl#L248) / [4416](raw/2.jsonl#L250) / [4416](raw/3.jsonl#L248) | 448.0 |
| 1022 | [5056](raw/1.jsonl#L257) / [5056](raw/2.jsonl#L253) / [5056](raw/3.jsonl#L261) | [3840](raw/1.jsonl#L259) / [3840](raw/2.jsonl#L259) / [3840](raw/3.jsonl#L254) | 1216.0 |
| 1023 | [4544](raw/1.jsonl#L268) / [4544](raw/2.jsonl#L269) / [4544](raw/3.jsonl#L268) | [4096](raw/1.jsonl#L274) / [4096](raw/2.jsonl#L276) / [4096](raw/3.jsonl#L265) | 448.0 |
| 1024 | [5184](raw/1.jsonl#L281) / [5184](raw/2.jsonl#L288) / [5184](raw/3.jsonl#L277) | [4288](raw/1.jsonl#L279) / [4288](raw/2.jsonl#L277) / [4288](raw/3.jsonl#L284) | 896.0 |

### Interval 10

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [4352](raw/1.jsonl#L9) / [4352](raw/2.jsonl#L11) / [4352](raw/3.jsonl#L5) | [3776](raw/1.jsonl#L10) / [3776](raw/2.jsonl#L7) / [3776](raw/3.jsonl#L3) | 576.0 |
| 1002 | [5376](raw/1.jsonl#L19) / [5376](raw/2.jsonl#L15) / [5376](raw/3.jsonl#L13) | [5312](raw/1.jsonl#L15) / [5312](raw/2.jsonl#L14) / [5312](raw/3.jsonl#L16) | 64.0 |
| 1003 | [3840](raw/1.jsonl#L28) / [3840](raw/2.jsonl#L26) / [3840](raw/3.jsonl#L26) | [3584](raw/1.jsonl#L31) / [3584](raw/2.jsonl#L36) / [3584](raw/3.jsonl#L27) | 256.0 |
| 1004 | [6208](raw/1.jsonl#L39) / [6208](raw/2.jsonl#L45) / [6208](raw/3.jsonl#L39) | [6080](raw/1.jsonl#L46) / [6080](raw/2.jsonl#L44) / [6080](raw/3.jsonl#L38) | 128.0 |
| 1005 | [6464](raw/1.jsonl#L57) / [6464](raw/2.jsonl#L58) / [6464](raw/3.jsonl#L51) | [5888](raw/1.jsonl#L60) / [5888](raw/2.jsonl#L52) / [5888](raw/3.jsonl#L56) | 576.0 |
| 1006 | [5632](raw/1.jsonl#L63) / [5632](raw/2.jsonl#L69) / [5632](raw/3.jsonl#L67) | [5312](raw/1.jsonl#L64) / [5312](raw/2.jsonl#L61) / [5312](raw/3.jsonl#L66) | 320.0 |
| 1007 | [6208](raw/1.jsonl#L76) / [6208](raw/2.jsonl#L81) / [6208](raw/3.jsonl#L83) | [5760](raw/1.jsonl#L73) / [5760](raw/2.jsonl#L76) / [5760](raw/3.jsonl#L75) | 448.0 |
| 1008 | [6784](raw/1.jsonl#L95) / [6784](raw/2.jsonl#L95) / [6784](raw/3.jsonl#L95) | [5568](raw/1.jsonl#L87) / [5568](raw/2.jsonl#L93) / [5568](raw/3.jsonl#L87) | 1216.0 |
| 1009 | [4864](raw/1.jsonl#L101) / [4864](raw/2.jsonl#L97) / [4864](raw/3.jsonl#L98) | [4160](raw/1.jsonl#L107) / [4160](raw/2.jsonl#L102) / [4160](raw/3.jsonl#L100) | 704.0 |
| 1010 | [6528](raw/1.jsonl#L109) / [6528](raw/2.jsonl#L118) / [6528](raw/3.jsonl#L113) | [5632](raw/1.jsonl#L118) / [5632](raw/2.jsonl#L120) / [5632](raw/3.jsonl#L117) | 896.0 |
| 1011 | [5888](raw/1.jsonl#L125) / [5888](raw/2.jsonl#L122) / [5888](raw/3.jsonl#L129) | [5696](raw/1.jsonl#L132) / [5696](raw/2.jsonl#L123) / [5696](raw/3.jsonl#L126) | 192.0 |
| 1012 | [6016](raw/1.jsonl#L138) / [6016](raw/2.jsonl#L139) / [6016](raw/3.jsonl#L136) | [5440](raw/1.jsonl#L134) / [5440](raw/2.jsonl#L144) / [5440](raw/3.jsonl#L133) | 576.0 |
| 1013 | [5248](raw/1.jsonl#L149) / [5248](raw/2.jsonl#L155) / [5248](raw/3.jsonl#L152) | [5184](raw/1.jsonl#L153) / [5184](raw/2.jsonl#L149) / [5184](raw/3.jsonl#L151) | 64.0 |
| 1014 | [4992](raw/1.jsonl#L168) / [4992](raw/2.jsonl#L165) / [4992](raw/3.jsonl#L157) | [4288](raw/1.jsonl#L163) / [4288](raw/2.jsonl#L160) / [4288](raw/3.jsonl#L161) | 704.0 |
| 1015 | [6976](raw/1.jsonl#L170) / [6976](raw/2.jsonl#L179) / [6976](raw/3.jsonl#L172) | [6016](raw/1.jsonl#L176) / [6016](raw/2.jsonl#L173) / [6016](raw/3.jsonl#L179) | 960.0 |
| 1016 | [5824](raw/1.jsonl#L184) / [5824](raw/2.jsonl#L186) / [5824](raw/3.jsonl#L184) | [5440](raw/1.jsonl#L185) / [5440](raw/2.jsonl#L181) / [5440](raw/3.jsonl#L188) | 384.0 |
| 1017 | [5760](raw/1.jsonl#L203) / [5760](raw/2.jsonl#L200) / [5760](raw/3.jsonl#L199) | [5312](raw/1.jsonl#L196) / [5312](raw/2.jsonl#L198) / [5312](raw/3.jsonl#L196) | 448.0 |
| 1018 | [5952](raw/1.jsonl#L210) / [5952](raw/2.jsonl#L206) / [5952](raw/3.jsonl#L212) | [5888](raw/1.jsonl#L216) / [5888](raw/2.jsonl#L216) / [5888](raw/3.jsonl#L207) | 64.0 |
| 1019 | [5376](raw/1.jsonl#L220) / [5376](raw/2.jsonl#L217) / [5376](raw/3.jsonl#L222) | [5184](raw/1.jsonl#L221) / [5184](raw/2.jsonl#L224) / [5184](raw/3.jsonl#L220) | 192.0 |
| 1020 | [5440](raw/1.jsonl#L232) / [5440](raw/2.jsonl#L235) / [5440](raw/3.jsonl#L238) | [4992](raw/1.jsonl#L235) / [4992](raw/2.jsonl#L238) / [4992](raw/3.jsonl#L240) | 448.0 |
| 1021 | [4864](raw/1.jsonl#L246) / [4864](raw/2.jsonl#L251) / [4864](raw/3.jsonl#L241) | [4608](raw/1.jsonl#L250) / [4608](raw/2.jsonl#L245) / [4608](raw/3.jsonl#L242) | 256.0 |
| 1022 | [5120](raw/1.jsonl#L254) / [5120](raw/2.jsonl#L254) / [5120](raw/3.jsonl#L255) | [4736](raw/1.jsonl#L255) / [4736](raw/2.jsonl#L258) / [4736](raw/3.jsonl#L263) | 384.0 |
| 1023 | [4672](raw/1.jsonl#L271) / [4672](raw/2.jsonl#L268) / [4672](raw/3.jsonl#L272) | [4416](raw/1.jsonl#L272) / [4416](raw/2.jsonl#L273) / [4416](raw/3.jsonl#L273) | 256.0 |
| 1024 | [5248](raw/1.jsonl#L285) / [5248](raw/2.jsonl#L286) / [5248](raw/3.jsonl#L280) | [4416](raw/1.jsonl#L288) / [4416](raw/2.jsonl#L278) / [4416](raw/3.jsonl#L282) | 832.0 |

### Interval 20

| Seed | FIFO | Latest | Mean saved |
|---:|---:|---:|---:|
| 1001 | [4352](raw/1.jsonl#L5) / [4352](raw/2.jsonl#L1) / [4352](raw/3.jsonl#L10) | [4352](raw/1.jsonl#L7) / [4352](raw/2.jsonl#L3) / [4352](raw/3.jsonl#L11) | 0.0 |
| 1002 | [5440](raw/1.jsonl#L17) / [5440](raw/2.jsonl#L17) / [5440](raw/3.jsonl#L17) | [5440](raw/1.jsonl#L18) / [5440](raw/2.jsonl#L19) / [5440](raw/3.jsonl#L20) | 0.0 |
| 1003 | [3840](raw/1.jsonl#L27) / [3840](raw/2.jsonl#L34) / [3840](raw/3.jsonl#L36) | [3840](raw/1.jsonl#L30) / [3840](raw/2.jsonl#L31) / [3840](raw/3.jsonl#L25) | 0.0 |
| 1004 | [6336](raw/1.jsonl#L41) / [6336](raw/2.jsonl#L41) / [6336](raw/3.jsonl#L37) | [6336](raw/1.jsonl#L44) / [6336](raw/2.jsonl#L43) / [6336](raw/3.jsonl#L40) | 0.0 |
| 1005 | [6592](raw/1.jsonl#L54) / [6592](raw/2.jsonl#L51) / [6592](raw/3.jsonl#L58) | [6400](raw/1.jsonl#L58) / [6400](raw/2.jsonl#L60) / [6400](raw/3.jsonl#L59) | 192.0 |
| 1006 | [5696](raw/1.jsonl#L70) / [5696](raw/2.jsonl#L68) / [5696](raw/3.jsonl#L64) | [5696](raw/1.jsonl#L66) / [5696](raw/2.jsonl#L71) / [5696](raw/3.jsonl#L68) | 0.0 |
| 1007 | [6208](raw/1.jsonl#L74) / [6208](raw/2.jsonl#L75) / [6208](raw/3.jsonl#L74) | [6208](raw/1.jsonl#L82) / [6208](raw/2.jsonl#L80) / [6208](raw/3.jsonl#L76) | 0.0 |
| 1008 | [6784](raw/1.jsonl#L91) / [6784](raw/2.jsonl#L87) / [6784](raw/3.jsonl#L86) | [6400](raw/1.jsonl#L85) / [6400](raw/2.jsonl#L91) / [6400](raw/3.jsonl#L90) | 384.0 |
| 1009 | [5056](raw/1.jsonl#L106) / [5056](raw/2.jsonl#L106) / [5056](raw/3.jsonl#L99) | [4928](raw/1.jsonl#L100) / [4928](raw/2.jsonl#L101) / [4928](raw/3.jsonl#L105) | 128.0 |
| 1010 | [6528](raw/1.jsonl#L114) / [6528](raw/2.jsonl#L117) / [6528](raw/3.jsonl#L118) | [6336](raw/1.jsonl#L113) / [6336](raw/2.jsonl#L115) / [6336](raw/3.jsonl#L114) | 192.0 |
| 1011 | [5888](raw/1.jsonl#L131) / [5888](raw/2.jsonl#L130) / [5888](raw/3.jsonl#L128) | [5824](raw/1.jsonl#L128) / [5824](raw/2.jsonl#L127) / [5824](raw/3.jsonl#L131) | 64.0 |
| 1012 | [6016](raw/1.jsonl#L140) / [6016](raw/2.jsonl#L136) / [6016](raw/3.jsonl#L137) | [5632](raw/1.jsonl#L133) / [5632](raw/2.jsonl#L143) / [5632](raw/3.jsonl#L142) | 384.0 |
| 1013 | [5248](raw/1.jsonl#L146) / [5248](raw/2.jsonl#L148) / [5248](raw/3.jsonl#L155) | [5184](raw/1.jsonl#L147) / [5184](raw/2.jsonl#L146) / [5184](raw/3.jsonl#L153) | 64.0 |
| 1014 | [4992](raw/1.jsonl#L157) / [4992](raw/2.jsonl#L166) / [4992](raw/3.jsonl#L163) | [4992](raw/1.jsonl#L160) / [4992](raw/2.jsonl#L159) / [4992](raw/3.jsonl#L158) | 0.0 |
| 1015 | [7552](raw/1.jsonl#L179) / [7552](raw/2.jsonl#L169) / [7552](raw/3.jsonl#L170) | [6784](raw/1.jsonl#L173) / [6784](raw/2.jsonl#L177) / [6784](raw/3.jsonl#L180) | 768.0 |
| 1016 | [5952](raw/1.jsonl#L186) / [5952](raw/2.jsonl#L182) / [5952](raw/3.jsonl#L187) | [5888](raw/1.jsonl#L189) / [5888](raw/2.jsonl#L187) / [5888](raw/3.jsonl#L189) | 64.0 |
| 1017 | [6016](raw/1.jsonl#L193) / [6016](raw/2.jsonl#L196) / [6016](raw/3.jsonl#L197) | [6016](raw/1.jsonl#L198) / [6016](raw/2.jsonl#L204) / [6016](raw/3.jsonl#L204) | 0.0 |
| 1018 | [5952](raw/1.jsonl#L211) / [5952](raw/2.jsonl#L208) / [5952](raw/3.jsonl#L210) | [5888](raw/1.jsonl#L208) / [5888](raw/2.jsonl#L211) / [5888](raw/3.jsonl#L215) | 64.0 |
| 1019 | [5376](raw/1.jsonl#L217) / [5376](raw/2.jsonl#L221) / [5376](raw/3.jsonl#L223) | [5312](raw/1.jsonl#L222) / [5312](raw/2.jsonl#L226) / [5312](raw/3.jsonl#L217) | 64.0 |
| 1020 | [5440](raw/1.jsonl#L237) / [5440](raw/2.jsonl#L237) / [5440](raw/3.jsonl#L229) | [5312](raw/1.jsonl#L231) / [5312](raw/2.jsonl#L236) / [5312](raw/3.jsonl#L233) | 128.0 |
| 1021 | [4864](raw/1.jsonl#L252) / [4864](raw/2.jsonl#L248) / [4864](raw/3.jsonl#L246) | [4800](raw/1.jsonl#L249) / [4800](raw/2.jsonl#L244) / [4800](raw/3.jsonl#L249) | 64.0 |
| 1022 | [5120](raw/1.jsonl#L260) / [5120](raw/2.jsonl#L261) / [5120](raw/3.jsonl#L256) | [5120](raw/1.jsonl#L264) / [5120](raw/2.jsonl#L260) / [5120](raw/3.jsonl#L257) | 0.0 |
| 1023 | [4672](raw/1.jsonl#L266) / [4672](raw/2.jsonl#L267) / [4672](raw/3.jsonl#L267) | [4672](raw/1.jsonl#L276) / [4672](raw/2.jsonl#L270) / [4672](raw/3.jsonl#L270) | 0.0 |
| 1024 | [5312](raw/1.jsonl#L286) / [5312](raw/2.jsonl#L282) / [5312](raw/3.jsonl#L279) | [5184](raw/1.jsonl#L277) / [5184](raw/2.jsonl#L283) / [5184](raw/3.jsonl#L286) | 128.0 |
