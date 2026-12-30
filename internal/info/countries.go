// SPDX-License-Identifier: GPL-3.0-or-later

package info

import "strings"

// Two-letter country codes as the three-letter sports codes that JudoShiai uses. From compdesk-hall.
const sports = "AF:AFG AL:ALB DZ:ALG AD:AND AO:ANG AG:ANT AR:ARG AM:ARM AW:ARU AS:ASA AU:AUS AT:AUT AZ:AZE BS:BAH BD:BAN BB:BAR BI:BDI BE:BEL BJ:BEN BM:BER BT:BHU BA:BIH BZ:BIZ BY:BLR BO:BOL BW:BOT BR:BRA BH:BRN BN:BRU BG:BUL BF:BUR CF:CAF KH:CAM CA:CAN KY:CAY CG:CGO TD:CHA CL:CHI CN:CHN CI:CIV CM:CMR CD:COD CK:COK CO:COL KM:COM CV:CPV CR:CRC HR:CRO CU:CUB CY:CYP CZ:CZE DK:DEN DJ:DJI DM:DMA DO:DOM EC:ECU EG:EGY ER:ERI SV:ESA ES:ESP EE:EST ET:ETH FJ:FIJ FI:FIN FO:FAR FR:FRA FM:FSM GA:GAB GM:GAM GB:GBR GW:GBS GE:GEO GQ:GEQ DE:GER GH:GHA GR:GRE GD:GRN GT:GUA GN:GUI GU:GUM GY:GUY HT:HAI HK:HKG HN:HON HU:HUN ID:INA IN:IND IR:IRI IE:IRL IQ:IRQ IS:ISL IL:ISR VI:ISV IT:ITA VG:IVB JM:JAM JO:JOR JP:JPN KZ:KAZ KE:KEN KG:KGZ KI:KIR KR:KOR XK:KOS SA:KSA KW:KUW LA:LAO LV:LAT LY:LBA LB:LBN LR:LBR LC:LCA LS:LES LI:LIE LT:LTU LU:LUX MO:MAC MG:MAD MA:MAR MY:MAS MW:MAW MD:MDA MV:MDV MX:MEX MN:MGL MH:MHL MK:MKD ML:MLI MT:MLT ME:MNE MC:MON MZ:MOZ MU:MRI MR:MTN MM:MYA NA:NAM NI:NCA NL:NED NP:NEP NG:NGR NE:NIG NO:NOR NR:NRU NZ:NZL OM:OMA PK:PAK PA:PAN PY:PAR PE:PER PH:PHI PS:PLE PW:PLW PG:PNG PL:POL PT:POR KP:PRK PR:PUR QA:QAT RO:ROU ZA:RSA RU:RUS RW:RWA WS:SAM SN:SEN SC:SEY SG:SGP KN:SKN SL:SLE SI:SLO SM:SMR SB:SOL SO:SOM RS:SRB LK:SRI SS:SSD ST:STP SD:SUD CH:SUI SR:SUR SK:SVK SE:SWE SZ:SWZ SY:SYR TZ:TAN TO:TGA TH:THA TJ:TJK TM:TKM TL:TLS TG:TOG TW:TPE TT:TTO TN:TUN TR:TUR TV:TUV AE:UAE UG:UGA UA:UKR UY:URU US:USA UZ:UZB VU:VAN VE:VEN VN:VIE VC:VIN YE:YEM ZM:ZAM ZW:ZIM"

// Codes in use beside them: the parts of Great Britain, older ones, and the ISO codes that differ.
const also = "gb-eng:ENG gb-sct:SCO gb-wls:WAL gb-nir:NIR lb:LIB ro:ROM sg:SIN de:DEU dk:DNK nl:NLD ch:CHE hr:HRV gr:GRC pt:PRT bg:BGR lv:LVA si:SVN za:ZAF dz:DZA sa:SAU ae:ARE ir:IRN tw:TWN mn:MNG id:IDN ph:PHL my:MYS vn:VNM cl:CHL pr:PRI"

var iso = func() map[string]string {
	m := map[string]string{}
	for _, x := range strings.Fields(sports + " " + also) {
		two, three, _ := strings.Cut(x, ":")
		m[three] = strings.ToLower(two)
		if len(two) == 2 {
			m[two] = strings.ToLower(two)
		}
	}
	return m
}()

// Flag gives the name of the picture, "se" for SE and SWE. Empty when the code is not known.
func Flag(country string) string { return iso[strings.ToUpper(strings.TrimSpace(country))] }
