package xdxf

import "strings"

const knownLangCodesList = "aa aar ab abk ady ae af afr aib ain ak aka alb alg am amh an ang ar ara arc arg arm arn as asm ast av ava ave ay aya aym az aze ba bak bam baq bci be bel ben bg bh bi bih bis bm bn bnt bo bod bos br bre bs bul bur ca cat ce ceb ces ch cha che chi chn chu chv cma cmn co cor cos cr cre cs cu cv cy cym cze da dan de deu div dng dut dv dyu dz dzo ee el ell en eng enm eo epo es esp est et eu eus ewe fa fao fas ff fi fij fil fin fj fo fr fra fre fro fry fuc fuf ful fy ga gd geo ger gju gl gla gle glg glv gn got gr grc gre grn gu guj gv gwc ha hat hau haw hbs he heb her hi hin hmo hnd hno ho hr hrv ht hu hun hy hye hz ia ibo ice id ido ie ig ii iii ik ike iku ile ina ind io ipk is isl it ita iu ja jav jb jbo jpn jv ka kal kan kas kat kau kaz kea kg kha khm ki kik kin kir kj kk kl km kn ko kom kon kor kr ks ku kua kur kv kw ky la lao lat lav lb lg li lim lin lit lkt lld ln lo lt ltz lu lub lug lv mac mah mal mao mar mas may mg mh mi mk mkd ml mlg mlt mn mnc mo mol mon mr mri ms mt my mya na nau nav nb nbl nd nde ndo ne nep ng nl nld nn nno no nob non nor nr nrf nv ny nya oc oci oj oji om or ori orm ory os oss ota pa pan per pi pl pli pol por prp ps pt pus qu que rm rn ro roh ron ru rum run rus rw sa sag san sc scr sd se sg sh shr si sin sk sl slk slo slv sm sme smo sn sna snd so som sot spa sq sqi sr srd srp ss ssw st su sun sv sw swa swe syc ta tah tam tat te tel tg tgk tgl th tha ti tib tir tk tl tn to ton tr trw ts tsn tso tt tuk tur tw twi ty ug uig uk ukr ur urd uz uzb ve ven vi vie vo vol wa wel wln wo wol xcl xh xho yi yid yo yor yue za zh zha zho zu zul"

var knownLangCodes = func() map[string]struct{} {
	result := make(map[string]struct{}, 512)
	for _, code := range strings.Fields(knownLangCodesList) {
		result[code] = struct{}{}
	}
	return result
}()

var rtlLangCodes = map[string]struct{}{
	"ae":  {},
	"ave": {},
	"ar":  {},
	"ara": {},
	"arc": {},
	"syc": {},
	"dv":  {},
	"div": {},
	"fa":  {},
	"per": {},
	"fas": {},
	"prp": {},
	"gju": {},
	"gwc": {},
	"ha":  {},
	"hau": {},
	"he":  {},
	"heb": {},
	"hnd": {},
	"hno": {},
	"ota": {},
	"ur":  {},
	"urd": {},
}
