/**
 * 六十四卦教学数据。
 *
 * 卦名、上下卦、八宫归属与世应位置悉与 paipan/liuyao/hexagram.go 保持一致；
 * 卦辞采《周易》通行本，白话寓意与提醒为学习性整理，不作为唯一解释。
 */

export interface TrigramInfo {
  name: string
  symbol: string
  nature: string
  element: string
  /** 自下而上三爻，true 为阳。 */
  bits: [boolean, boolean, boolean]
}

export const TRIGRAMS: TrigramInfo[] = [
  { name: '乾', symbol: '☰', nature: '天', element: '金', bits: [true, true, true] },
  { name: '兑', symbol: '☱', nature: '泽', element: '金', bits: [true, true, false] },
  { name: '离', symbol: '☲', nature: '火', element: '火', bits: [true, false, true] },
  { name: '震', symbol: '☳', nature: '雷', element: '木', bits: [true, false, false] },
  { name: '巽', symbol: '☴', nature: '风', element: '木', bits: [false, true, true] },
  { name: '坎', symbol: '☵', nature: '水', element: '水', bits: [false, true, false] },
  { name: '艮', symbol: '☶', nature: '山', element: '土', bits: [false, false, true] },
  { name: '坤', symbol: '☷', nature: '地', element: '土', bits: [false, false, false] }
]

/** 按 [上卦][下卦] 排列，顺序：乾兑离震巽坎艮坤。 */
export const HEXAGRAM_NAMES: string[][] = [
  ['乾为天', '天泽履', '天火同人', '天雷无妄', '天风姤', '天水讼', '天山遁', '天地否'],
  ['泽天夬', '兑为泽', '泽火革', '泽雷随', '泽风大过', '泽水困', '泽山咸', '泽地萃'],
  ['火天大有', '火泽睽', '离为火', '火雷噬嗑', '火风鼎', '火水未济', '火山旅', '火地晋'],
  ['雷天大壮', '雷泽归妹', '雷火丰', '震为雷', '雷风恒', '雷水解', '雷山小过', '雷地豫'],
  ['风天小畜', '风泽中孚', '风火家人', '风雷益', '巽为风', '风水涣', '风山渐', '风地观'],
  ['水天需', '水泽节', '水火既济', '水雷屯', '水风井', '坎为水', '水山蹇', '水地比'],
  ['山天大畜', '山泽损', '山火贲', '山雷颐', '山风蛊', '山水蒙', '艮为山', '山地剥'],
  ['地天泰', '地泽临', '地火明夷', '地雷复', '地风升', '地水师', '地山谦', '坤为地']
]

/** 八宫卦序，按 [卦宫][0 本宫、1—5 世、6 游魂、7 归魂]。 */
export const PALACE_HEXAGRAMS: string[][] = [
  ['乾为天', '天风姤', '天山遁', '天地否', '风地观', '山地剥', '火地晋', '火天大有'],
  ['兑为泽', '泽水困', '泽地萃', '泽山咸', '水山蹇', '地山谦', '雷山小过', '雷泽归妹'],
  ['离为火', '火山旅', '火风鼎', '火水未济', '山水蒙', '风水涣', '天水讼', '天火同人'],
  ['震为雷', '雷地豫', '雷水解', '雷风恒', '地风升', '水风井', '泽风大过', '泽雷随'],
  ['巽为风', '风天小畜', '风火家人', '风雷益', '天雷无妄', '火雷噬嗑', '山雷颐', '山风蛊'],
  ['坎为水', '水泽节', '水雷屯', '水火既济', '泽火革', '雷火丰', '地火明夷', '地水师'],
  ['艮为山', '山火贲', '山天大畜', '山泽损', '火泽睽', '天泽履', '风泽中孚', '风山渐'],
  ['坤为地', '地雷复', '地泽临', '地天泰', '雷天大壮', '泽天夬', '水天需', '水地比']
]

export const RANK_NAMES = ['本宫', '一世', '二世', '三世', '四世', '五世', '游魂', '归魂']
export const SHI_YAO_BY_RANK = [6, 1, 2, 3, 4, 5, 4, 3]

import { HEXAGRAM_DOMAINS } from './hexagramDomains'
import type { HexagramDomains } from './hexagramDomains'

export interface HexagramEntry {
  name: string
  upper: number
  lower: number
  upperTrigram: TrigramInfo
  lowerTrigram: TrigramInfo
  palaceIndex: number
  palace: string
  palaceElement: string
  rankIndex: number
  rank: string
  shi: number
  ying: number
  /** 自下而上六爻，true 为阳。 */
  lines: boolean[]
  judgment: string
  meaning: string
  advice: string
  keywords: string[]
  domains: HexagramDomains
}

interface HexagramSeed {
  name: string
  judgment: string
  meaning: string
  advice: string
  keywords: string[]
}

const SEEDS: HexagramSeed[] = [
  // 上乾
  {
    name: '乾为天',
    judgment: '元亨利贞。',
    keywords: ['刚健', '创始', '自强'],
    meaning: '六爻纯阳，天道运行不息。象征开创、领导与进取，潜力与能量都很充足；但越在顺境越要守正、戒骄，懂得进退。',
    advice: '主动开局，同时留一分节制。'
  },
  {
    name: '天泽履',
    judgment: '履虎尾，不咥人，亨。',
    keywords: ['践行', '礼度', '谨慎'],
    meaning: '上天下泽，如踩着虎尾前行。象征实践、礼仪与谨慎处险；面对强势环境，守住分寸与礼数，反而能化险为夷。',
    advice: '该走的路要走，但脚下要有分寸。'
  },
  {
    name: '天火同人',
    judgment: '同人于野，亨。利涉大川，利君子贞。',
    keywords: ['同心', '合作', '公义'],
    meaning: '天与火同明，志同道合。象征团结、共识与公共合作；宜开诚布公、求同存异，把目标放在共同利益而非小圈子上。',
    advice: '先把共同目标说清，再谈分工。'
  },
  {
    name: '天雷无妄',
    judgment: '元亨利贞。其匪正有眚，不利有攸往。',
    keywords: ['真实', '本分', '守正'],
    meaning: '天下雷行，万物自然生长。象征不妄为、守本分与意外之象；顺理而行则吉，投机取巧、心存侥幸反易招无妄之灾。',
    advice: '少一点歪心思，事情反而顺。'
  },
  {
    name: '天风姤',
    judgment: '女壮，勿用取女。',
    keywords: ['邂逅', '渗透', '辨察'],
    meaning: '天下有风，不期而遇。象征邂逅、渗透与意外因素；新机会或新干扰来得突然，要先看清来者，再决定是否接纳。',
    advice: '突然出现的东西，先看清再靠近。'
  },
  {
    name: '天水讼',
    judgment: '有孚窒惕，中吉，终凶。利见大人，不利涉大川。',
    keywords: ['争讼', '分歧', '止争'],
    meaning: '天与水背行，争讼之象。象征分歧、争执与边界问题；宜见好就收、借助公道之人调停，不宜把冲突推到极端。',
    advice: '争的是理，不是气；能和解就别耗到底。'
  },
  {
    name: '天山遁',
    judgment: '亨，小利贞。',
    keywords: ['退避', '保身', '远害'],
    meaning: '天下有山，山高而天远。象征退让、隐忍与战略性后撤；形势不利时及时抽身、保存实力，不是怯懦而是明智。',
    advice: '看清不对就撤，退一步是为了不被拖下水。'
  },
  {
    name: '天地否',
    judgment: '否之匪人，不利君子贞，大往小来。',
    keywords: ['闭塞', '阻隔', '守正'],
    meaning: '天地不交，上下阻隔。象征闭塞、停滞与沟通失灵；宜守正自持、减少消耗，把精力留给局面转机之时。',
    advice: '局面不通时，先保住自己不要乱。'
  },
  // 上兑
  {
    name: '泽天夬',
    judgment: '扬于王庭，孚号有厉。告自邑，不利即戎，利有攸往。',
    keywords: ['决断', '清除', '公开'],
    meaning: '泽水上涨至天，决而必溢。象征决断、清除与公开处理；该做决定时不要拖泥带水，但也要讲方式、留余地。',
    advice: '该断就断，但别把决绝当威风。'
  },
  {
    name: '兑为泽',
    judgment: '亨，利贞。',
    keywords: ['和悦', '交流', '口舌'],
    meaning: '两泽相重，泽润万物。象征喜悦、交流与和悦；真诚沟通能带来合作，但一味讨好或图口舌之快也容易惹麻烦。',
    advice: '会说话是本事，管住嘴更是。'
  },
  {
    name: '泽火革',
    judgment: '己日乃孚。元亨利贞，悔亡。',
    keywords: ['变革', '时机', '更新'],
    meaning: '泽中有火，水火相息。象征变革、更新与时机；改变需要理由、时机与信任基础，等到水到渠成，旧弊才能真被革除。',
    advice: '想改变，先把时机和信任都备齐。'
  },
  {
    name: '泽雷随',
    judgment: '元亨利贞，无咎。',
    keywords: ['随顺', '择时', '跟从'],
    meaning: '泽中有雷，雷随时藏。象征跟随、适应与顺势；跟对人、看准时势再行动，但随顺不等于盲目从众。',
    advice: '可以随势，但别把方向交给别人。'
  },
  {
    name: '泽风大过',
    judgment: '栋桡，利有攸往，亨。',
    keywords: ['超载', '非常', '担当'],
    meaning: '泽水没木，栋梁弯曲。象征超载、非常之举与结构失衡；非常时期需非常担当，但也要先加固承重点。',
    advice: '压力过大时，先加固结构而不是硬扛。'
  },
  {
    name: '泽水困',
    judgment: '亨，贞，大人吉，无咎，有言不信。',
    keywords: ['困顿', '匮乏', '守心'],
    meaning: '泽中无水，泽枯而困。象征资源匮乏、受制与表达不畅；困境中先守心、少说多做，等待外部条件变化。',
    advice: '说不动的时候，先做一点能改变现状的事。'
  },
  {
    name: '泽山咸',
    judgment: '亨，利贞，取女吉。',
    keywords: ['感应', '情感', '交流'],
    meaning: '山上有泽，山泽通气。象征感应、吸引与情感交流；真诚自然最能打动人，但感情用事也需要分寸。',
    advice: '真心要有，边界也要有。'
  },
  {
    name: '泽地萃',
    judgment: '亨。王假有庙，利见大人，亨，利贞。用大牲吉，利有攸往。',
    keywords: ['汇聚', '整合', '秩序'],
    meaning: '泽上于地，水聚成泽。象征聚集、整合与共同目标；人和资源聚在一起时，需要共同信念与秩序来维系。',
    advice: '聚人容易聚心难，先把共同目标立起来。'
  },
  // 上离
  {
    name: '火天大有',
    judgment: '元亨。',
    keywords: ['丰有', '包容', '分享'],
    meaning: '火在天上，普照万物。象征丰盛、收获与资源充足；拥有越多越要谦逊公正，善于分享与用人。',
    advice: '有资源时，格局决定能守多久。'
  },
  {
    name: '火泽睽',
    judgment: '小事吉。',
    keywords: ['分歧', '错位', '求同'],
    meaning: '火向上、泽向下，两相背离。象征分歧、错位与求同存异；大事难合时先做小事，从小处重新建立信任。',
    advice: '谈不拢就先合作一件小事。'
  },
  {
    name: '离为火',
    judgment: '利贞，亨。畜牝牛，吉。',
    keywords: ['光明', '文明', '依附'],
    meaning: '两离相重，火附物而明。象征光明、文明与依附；才华需要平台与依托，热情也需有所节制，柔顺守正则吉。',
    advice: '让自己发光，也要找对承载你的灯芯。'
  },
  {
    name: '火雷噬嗑',
    judgment: '亨。利用狱。',
    keywords: ['决断', '清除', '法度'],
    meaning: '雷电交合，口中有梗而咬合。象征排除障碍、明断是非；遇到卡点要敢于处理，但需有规则和证据。',
    advice: '该咬断的梗别拖，处理要有依据。'
  },
  {
    name: '火风鼎',
    judgment: '元吉，亨。',
    keywords: ['鼎新', '养贤', '稳重'],
    meaning: '木上有火，鼎烹之象。象征重塑、养贤与稳定成就；旧结构清理后，要用更好的制度和人才把新局面稳住。',
    advice: '砸掉旧锅之后，记得把新锅支稳。'
  },
  {
    name: '火水未济',
    judgment: '亨。小狐汔济，濡其尾，无攸利。',
    keywords: ['未成', '过渡', '再进'],
    meaning: '火向上、水向下，事犹未竟。象征未完成、过渡与重新出发；越接近成功越要谨慎，宜蓄力再进。',
    advice: '差最后一步时，慢一点就是快一点。'
  },
  {
    name: '火山旅',
    judgment: '小亨。旅贞吉。',
    keywords: ['行旅', '过渡', '谨慎'],
    meaning: '山上有火，火不居山。象征漂泊、暂居与外出；身处异乡或过渡期，宜低调谨慎、守礼守信，不要过度依赖环境。',
    advice: '在过渡期，先求稳再求好。'
  },
  {
    name: '火地晋',
    judgment: '康侯用锡马蕃庶，昼日三接。',
    keywords: ['晋升', '进取', '显明'],
    meaning: '火出地上，光明上升。象征晋升、展示与进展；宜顺势而上、积极表现，也要以德配位、不忘提携他人。',
    advice: '向上走的时候，别丢了让人信服的理由。'
  },
  // 上震
  {
    name: '雷天大壮',
    judgment: '利贞。',
    keywords: ['壮盛', '行动', '守正'],
    meaning: '雷在天上，阳刚壮盛。象征强盛、行动与自信；力量越大越要守正，避免逞强、越界或用力过猛。',
    advice: '有力量时，更要管住用力方式。'
  },
  {
    name: '雷泽归妹',
    judgment: '征凶，无攸利。',
    keywords: ['结合', '名分', '失衡'],
    meaning: '泽上有雷，少女随嫁。象征归属、结合与位置失衡；关系或合作中若名分、时机不对，勉强推进容易留下隐患。',
    advice: '关系不对等时，先看清位置再谈承诺。'
  },
  {
    name: '雷火丰',
    judgment: '亨。王假之，勿忧，宜日中。',
    keywords: ['丰盛', '高光', '守成'],
    meaning: '雷电齐至，光明盛大。象征盛大、丰足与高光时刻；日中则昃，越在顶峰越要防疏漏、保持清醒。',
    advice: '风光时多做备份，别让盛极变失控。'
  },
  {
    name: '震为雷',
    judgment: '亨。震来虩虩，笑言哑哑。震惊百里，不丧匕鬯。',
    keywords: ['震动', '警醒', '行动'],
    meaning: '两震相重，雷动惊惧。象征震动、警醒与行动；突发之事让人惊惧，但能守住节奏、反躬自省，反成转机。',
    advice: '先被吓一跳没关系，关键是稳住手里的东西。'
  },
  {
    name: '雷风恒',
    judgment: '亨，无咎，利贞，利有攸往。',
    keywords: ['恒久', '坚持', '秩序'],
    meaning: '雷风相与，恒久不息。象征恒常、坚持与稳定秩序；方向对了就持续做，但恒不是僵化，要守原则而通变化。',
    advice: '把对的事做成习惯，比一时热血更难。'
  },
  {
    name: '雷水解',
    judgment: '利西南。无所往，其来复吉。有攸往，夙吉。',
    keywords: ['解除', '缓解', '宽宥'],
    meaning: '雷雨大作，险难消散。象征解除、缓解与宽宥；问题该处理就尽快处理，解决后也要放下旧账，轻装再行。',
    advice: '该解开的结，越早解越省力。'
  },
  {
    name: '雷山小过',
    judgment: '亨，利贞。可小事，不可大事。飞鸟遗之音，不宜上宜下，大吉。',
    keywords: ['小过', '细节', '谨慎'],
    meaning: '山上有雷，小有过越。象征小有过度、细节调整与谨慎；适合处理小事、修补细节，不宜在此刻做重大冒险。',
    advice: '大事缓一缓，先把小问题修好。'
  },
  {
    name: '雷地豫',
    judgment: '利建侯行师。',
    keywords: ['预备', '振奋', '悦乐'],
    meaning: '雷出地奋，万物振作。象征预备、鼓舞与顺势而动；有热情也要有安排，避免乐极生散、只图一时痛快。',
    advice: '开心可以有，节奏不能丢。'
  },
  // 上巽
  {
    name: '风天小畜',
    judgment: '亨。密云不雨，自我西郊。',
    keywords: ['积累', '蓄势', '克制'],
    meaning: '风行天上，密云未雨。象征小有积蓄、暂时受制；力量还不够大，宜耐心打磨、以小步推进。',
    advice: '别急着放大招，先把小处做扎实。'
  },
  {
    name: '风泽中孚',
    judgment: '豚鱼吉。利涉大川，利贞。',
    keywords: ['诚信', '信任', '感通'],
    meaning: '泽上有风，风行泽上。象征诚信、信任与内心真诚；以诚待人能化解隔阂，但也要判断对象是否值得信任。',
    advice: '真诚是最好的通行证，但别把它交给不值得的人。'
  },
  {
    name: '风火家人',
    judgment: '利女贞。',
    keywords: ['齐家', '秩序', '责任'],
    meaning: '风自火出，由内及外。象征家庭、团队与内部秩序；各安其位、言行有度，内部稳了外部才顺。',
    advice: '先把内部关系理顺，外面的事才稳。'
  },
  {
    name: '风雷益',
    judgment: '利有攸往，利涉大川。',
    keywords: ['增益', '助力', '共赢'],
    meaning: '风雷相助，损上益下。象征增益、助力与共赢；把资源给到真正需要的地方，才能形成正向循环。',
    advice: '先让别人受益，路会越走越宽。'
  },
  {
    name: '巽为风',
    judgment: '小亨。利有攸往，利见大人。',
    keywords: ['渗透', '柔顺', '灵活'],
    meaning: '两巽相重，风行无孔不入。象征渗透、顺从与灵活；以柔入事、反复沟通能成小功，但要有原则，不可一味迎合。',
    advice: '柔一点没关系，但别把底线也柔没了。'
  },
  {
    name: '风水涣',
    judgment: '亨。王假有庙，利涉大川，利贞。',
    keywords: ['涣散', '疏导', '凝聚'],
    meaning: '风行水上，水波涣散。象征离散、疏导与重新凝聚；人心或局面散了，要找到共同信念和可行方向，把散水导入正道。',
    advice: '先承认散，再找到让大家重新聚起来的理由。'
  },
  {
    name: '风山渐',
    judgment: '女归吉，利贞。',
    keywords: ['渐进', '有序', '稳成'],
    meaning: '山上有木，木渐长高。象征循序渐进、稳步发展；像女子出嫁一样按礼而行，过程中各归其位，不宜跳步。',
    advice: '一步一步来，反而到得稳。'
  },
  {
    name: '风地观',
    judgment: '盥而不荐，有孚颙若。',
    keywords: ['观察', '示范', '省察'],
    meaning: '风行地上，周览万物。象征观察、示范与审视；先看清楚再下结论，居上者更要以身作则。',
    advice: '多看一眼，再决定要不要开口。'
  },
  // 上坎
  {
    name: '水天需',
    judgment: '有孚，光亨，贞吉。利涉大川。',
    keywords: ['等待', '准备', '守信'],
    meaning: '云上于天，待时而雨。象征等待、准备与守信；需求尚未成熟时，养精蓄锐比贸然前冲更有利。',
    advice: '等不是躺平，是把条件备齐。'
  },
  {
    name: '水泽节',
    judgment: '亨。苦节不可贞。',
    keywords: ['节制', '规则', '适度'],
    meaning: '泽上有水，泽容量有限。象征节度、规则与适可而止；合理的限制能保护资源，但过度苛刻也会让人难以承受。',
    advice: '定规矩是为了走得远，不是为了把人卡死。'
  },
  {
    name: '水火既济',
    judgment: '亨，小利贞。初吉终乱。',
    keywords: ['已成', '平衡', '守成'],
    meaning: '水在火上，水火相交而事成。象征完成、平衡与秩序初定；事情做成后更易松懈生乱，需居安思危、守住收尾。',
    advice: '收尾比开局更考验人，别在最后松手。'
  },
  {
    name: '水雷屯',
    judgment: '元亨利贞，勿用有攸往，利建侯。',
    keywords: ['初创', '险阻', '蓄势'],
    meaning: '云雷交作，万物初生。象征起步阶段的阻难与积聚；宜建立秩序、寻求帮助，不可急躁冒进。',
    advice: '难在开头，先把人和规矩立住。'
  },
  {
    name: '水风井',
    judgment: '改邑不改井，无丧无得，往来井井。汔至，亦未繘井，羸其瓶，凶。',
    keywords: ['井养', '稳定', '修治'],
    meaning: '木上有水，井水养人。象征稳定的资源、秩序与公共滋养；井要常清、绳要够长，制度坏了就难供水。',
    advice: '维护好你赖以生存的那口“井”。'
  },
  {
    name: '坎为水',
    judgment: '习坎，有孚，维心亨，行有尚。',
    keywords: ['险陷', '考验', '定心'],
    meaning: '两坎相重，水流险陷。象征险阻、反复考验与心志；守住诚信与定力，在险中找可行之路，不宜盲闯。',
    advice: '遇险先稳住心，再找可走的那一步。'
  },
  {
    name: '水山蹇',
    judgment: '利西南，不利东北。利见大人，贞吉。',
    keywords: ['艰难', '受阻', '求助'],
    meaning: '山上有水，行路艰难。象征受阻、困顿与求助；不宜硬闯，宜停下来反省、寻找贵人与可行路径。',
    advice: '走不动时先停，不丢人，乱撞才危险。'
  },
  {
    name: '水地比',
    judgment: '吉。原筮，元永贞，无咎。不宁方来，后夫凶。',
    keywords: ['亲附', '合作', '择善'],
    meaning: '水在地上，亲密相依。象征亲附、合作与择友；宜坦诚相交、及早归队，但也要看清对方是否值得托付。',
    advice: '靠近对的人，比独自用力更重要。'
  },
  // 上艮
  {
    name: '山天大畜',
    judgment: '利贞，不家食吉，利涉大川。',
    keywords: ['蓄积', '涵养', '止健'],
    meaning: '天在山中，大有蓄积。象征厚积、节制与培养实力；能忍能藏，才能把资源变成真正的能力。',
    advice: '先把本事存够，再谈一鸣惊人。'
  },
  {
    name: '山泽损',
    judgment: '有孚，元吉，无咎，可贞，利有攸往。曷之用？二簋可用享。',
    keywords: ['减损', '取舍', '诚意'],
    meaning: '山下有泽，损下益上。象征舍弃、减负与有舍有得；减少不必要的欲望和负担，反而能换来更大的空间。',
    advice: '砍掉消耗项，才有余力做正事。'
  },
  {
    name: '山火贲',
    judgment: '亨。小利有攸往。',
    keywords: ['文饰', '形象', '适度'],
    meaning: '山下有火，文明相饰。象征装饰、文采与形象；适度的修饰能增色，过度包装会遮住实质。',
    advice: '包装是加分项，别让它变成主菜。'
  },
  {
    name: '山雷颐',
    judgment: '贞吉。观颐，自求口实。',
    keywords: ['颐养', '节制', '自求'],
    meaning: '山下有雷，颐养之象。象征养育、饮食与自我修养；看一个人如何养身、养心、养人，也要管好自己的口与欲望。',
    advice: '管住嘴和欲望，就是最基础的养生。'
  },
  {
    name: '山风蛊',
    judgment: '元亨。利涉大川，先甲三日，后甲三日。',
    keywords: ['积弊', '整治', '革新'],
    meaning: '山下有风，物腐生虫。象征积弊、整治与革新；老问题拖久了要动手术，先查因再下手，前后都要有安排。',
    advice: '旧账要清，但别只修表面。'
  },
  {
    name: '山水蒙',
    judgment: '亨。匪我求童蒙，童蒙求我。初筮告，再三渎，渎则不告。利贞。',
    keywords: ['启蒙', '求知', '教养'],
    meaning: '山下出泉，蒙昧待启。象征学习、启蒙与求知，需要主动请教、反复验证，教育与受教双方都要诚敬。',
    advice: '不懂就问，但问过要自己做功课。'
  },
  {
    name: '艮为山',
    judgment: '艮其背，不获其身；行其庭，不见其人。无咎。',
    keywords: ['止静', '界限', '沉静'],
    meaning: '两艮相重，山止之势。象征停止、界限与沉静；该停时停，守住自己的位置和节奏，不越界不妄动。',
    advice: '知道何时停下来，是另一种能力。'
  },
  {
    name: '山地剥',
    judgment: '不利有攸往。',
    keywords: ['剥落', '止损', '守本'],
    meaning: '山附于地，剥落之象。象征消退、剥离与结构性变化；不宜逆势扩张，宜止损、保核心、等待新周期。',
    advice: '该收就收，留住根基比硬撑重要。'
  },
  // 上坤
  {
    name: '地天泰',
    judgment: '小往大来，吉亨。',
    keywords: ['通泰', '交流', '和合'],
    meaning: '天地交泰，上下相通。象征通达、和合与顺遂；好局面来自沟通与协同，顺时也要防松懈。',
    advice: '顺的时候多修路，别等逆时再补。'
  },
  {
    name: '地泽临',
    judgment: '元亨利贞。至于八月有凶。',
    keywords: ['亲临', '时机', '督导'],
    meaning: '泽上有地，居高临下。象征临近、督导与亲临；机会来到时要主动靠近、认真照料，也要防盛极转衰。',
    advice: '机会来了就到位，别只在远处看。'
  },
  {
    name: '地火明夷',
    judgment: '利艰贞。',
    keywords: ['晦暗', '韬光', '守心'],
    meaning: '火入地中，光明受伤。象征才华受抑、环境昏暗；宜韬光养晦、坚守内心，不在不利时硬碰。',
    advice: '环境不对时，先保护好自己的光。'
  },
  {
    name: '地雷复',
    judgment: '亨。出入无疾，朋来无咎。反复其道，七日来复。利有攸往。',
    keywords: ['回复', '转机', '修正'],
    meaning: '雷在地中，一阳来复。象征回归、复苏与重新开始；错误可以修正，转机常在低谷之后，宜循序恢复。',
    advice: '回到正轨，不必急着一步到位。'
  },
  {
    name: '地风升',
    judgment: '元亨。用见大人，勿恤。南征吉。',
    keywords: ['上升', '积累', '进取'],
    meaning: '地中生木，积小成高。象征上升、成长与循序渐进；一步一步积累，宜主动进取、借助平台，不必急于求成。',
    advice: '每天长一点，别老想着一步登天。'
  },
  {
    name: '地水师',
    judgment: '贞，丈人吉，无咎。',
    keywords: ['统率', '纪律', '担当'],
    meaning: '地中有水，聚众出师。象征组织、纪律与担当；凡大事需有正当名义、可靠统领与严明规则。',
    advice: '带人做事，先立规矩再谈情面。'
  },
  {
    name: '地山谦',
    judgment: '亨，君子有终。',
    keywords: ['谦逊', '内敛', '有终'],
    meaning: '地中有山，高而能下。象征谦逊、内敛与有实力的低调；越有本事越要留余地，谦不是退缩而是修养。',
    advice: '真正稳的人，不需要处处证明自己。'
  },
  {
    name: '坤为地',
    judgment: '元亨，利牝马之贞。君子有攸往，先迷后得主，利。西南得朋，东北丧朋。安贞吉。',
    keywords: ['柔顺', '承载', '积累'],
    meaning: '六爻纯阴，大地承载万物。象征包容、配合、积累与厚德；宜顺势承接、脚踏实地，不宜争先出头。',
    advice: '先稳住根基，让事情自然成熟。'
  }
]

const trigramNames = TRIGRAMS.map((t) => t.name)

function buildHexagrams(): HexagramEntry[] {
  const meta = new Map<
    string,
    { upper: number; lower: number; palaceIndex: number; rankIndex: number }
  >()

  HEXAGRAM_NAMES.forEach((row, upper) => {
    row.forEach((name, lower) => {
      meta.set(name, { upper, lower, palaceIndex: -1, rankIndex: -1 })
    })
  })

  PALACE_HEXAGRAMS.forEach((row, palaceIndex) => {
    row.forEach((name, rankIndex) => {
      const item = meta.get(name)
      if (!item) throw new Error(`八宫表出现未知卦名：${name}`)
      item.palaceIndex = palaceIndex
      item.rankIndex = rankIndex
    })
  })

  if (SEEDS.length !== 64) throw new Error(`六十四卦资料数量错误：${SEEDS.length}`)
  const seen = new Set<string>()

  return SEEDS.map((seed) => {
    const item = meta.get(seed.name)
    if (!item) throw new Error(`未知卦名：${seed.name}`)
    if (seen.has(seed.name)) throw new Error(`卦名重复：${seed.name}`)
    if (item.palaceIndex < 0 || item.rankIndex < 0) {
      throw new Error(`卦名未归宫：${seed.name}`)
    }
    const domains = HEXAGRAM_DOMAINS[seed.name]
    if (!domains) throw new Error(`缺少分域详解：${seed.name}`)
    seen.add(seed.name)

    const upperTrigram = TRIGRAMS[item.upper]
    const lowerTrigram = TRIGRAMS[item.lower]
    const shi = SHI_YAO_BY_RANK[item.rankIndex]
    const ying = shi > 3 ? shi - 3 : shi + 3

    return {
      ...seed,
      domains,
      upper: item.upper,
      lower: item.lower,
      upperTrigram,
      lowerTrigram,
      palaceIndex: item.palaceIndex,
      palace: `${trigramNames[item.palaceIndex]}宫`,
      palaceElement: TRIGRAMS[item.palaceIndex].element,
      rankIndex: item.rankIndex,
      rank: RANK_NAMES[item.rankIndex],
      shi,
      ying,
      lines: [...lowerTrigram.bits, ...upperTrigram.bits]
    }
  })
}

export const HEXAGRAMS: HexagramEntry[] = buildHexagrams()