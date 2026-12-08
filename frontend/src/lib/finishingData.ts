export interface FinishingService {
  id: string;
  slug: string;
  title: string;
  titleAm: string;
  tagline: string;
  taglineAm: string;
  description: string;
  unitLabel: string;
  image: string;
  imagePos?: string;
  specs: string[];
  qaCheck: string;
  leadTime: string;
}

export interface PortfolioProject {
  id: string;
  title: string;
  clientType: string;
  sector: "Residential" | "Commercial" | "Hospitality";
  location: string;
  areaSqm: number;
  duration: string;
  year: string;
  image: string;
  gallery?: string[];
  imagePos?: string;
  summary: string;
  challenge: string;
  deliverables: string[];
  scopes: string[];
}

export interface FinishTier {
  id: "commercial" | "executive" | "luxury";
  name: string;
  subtitle: string;
  rateRange: string;
  idealFor: string;
  specsTable: { trade: string; detail: string }[];
  highlights: string[];
}

export interface Testimonial {
  quote: string;
  author: string;
  role: string;
  project: string;
}

export interface FAQItem {
  q: string;
  a: string;
}

export interface HeroStat {
  value: string;
  label: string;
  accent?: "white" | "primary" | "emerald";
}

export interface QAGate {
  gate: string;
  checks: string[];
}

export interface WebsiteCMSData {
  branding: {
    site_name: string;
    tagline: string;
    phone: string;
    email: string;
    address: string;
    hours: string;
    footer_bio: string;
    footer_bio_am: string;
    warranty_badge: string;
  };
  hero: {
    badge: string;
    badge_am: string;
    title_start: string;
    title_highlight: string;
    title_end: string;
    title_am: string;
    subtitle: string;
    subtitle_am: string;
    cta_primary: string;
    cta_secondary: string;
    hero_image: string;
    stats: HeroStat[];
  };
  about: {
    eyebrow: string;
    title: string;
    description: string;
    image: string;
    badge_title: string;
    badge_subtitle: string;
    highlights: string[];
    banner_title: string;
    banner_description: string;
    qa_gates: QAGate[];
  };
  services: FinishingService[];
  portfolio: PortfolioProject[];
  tiers: FinishTier[];
  testimonials: Testimonial[];
  faqs: FAQItem[];
  cta_banner: {
    eyebrow: string;
    title: string;
    description: string;
    primary_label: string;
    secondary_label: string;
  };
}

export const FINISHING_SERVICES: FinishingService[] = [
  {
    id: "gypsum-ceilings",
    slug: "Gypsum & Acoustic Ceilings",
    title: "Gypsum, POP & Acoustic Ceilings",
    titleAm: "ጂፕሰም እና የአኮስቲክ ጣሪያ ስራዎች",
    tagline: "Multi-level coffers, shadow gaps, and linear cove lighting.",
    taglineAm: "ዘመናዊ የጣሪያ ዲዛይን እና የተደበቀ መብራት",
    description:
      "Laser-leveled moisture-resistant and acoustic gypsum ceiling systems built with galvanized C-channel framing, clean shadow-gap reveals, and integrated architectural LED extrusions.",
    unitLabel: "m²",
    image: "/images/craft-joinery.jpg",
    imagePos: "object-top",
    leadTime: "2–4 weeks / floor",
    qaCheck: "Laser datum ±1.5mm tolerance & concealed access hatch verification",
    specs: [
      "12.5mm & 15mm moisture- and fire-rated gypsum boards",
      "Galvanized suspension grid & perimeter aluminum shadow trims",
      "Rockwool acoustic infill & perforated board reverberation control",
      "Flush-plastered linear LED aluminum profiles ready for drivers",
    ],
  },
  {
    id: "stone-tiling",
    slug: "Marble, Granite & Porcelain",
    title: "Marble, Granite & Porcelain Tiling",
    titleAm: "ማርብል፣ ግራናይት እና ፖርሴሊን ንጣፍ",
    tagline: "Bookmatched stone cladding, epoxy grouting & precision leveling.",
    taglineAm: "ትክክለኛ የድንጋይ እና ሴራሚክ ንጣፍ ስራ",
    description:
      "Zero-lippage floor and wall installations using C2TE S1 polymer adhesives, calibrated leveling systems, 45° mitered corners, and stain-proof two-component epoxy grout.",
    unitLabel: "m²",
    image: "/images/craft-stone.jpg",
    imagePos: "object-center",
    leadTime: "2–5 weeks",
    qaCheck: "Hollow-sound tap inspection, flood test & diamond crystallization",
    specs: [
      "Large-format sintered slabs, travertine & Italian marble",
      "Mechanical stainless anchor cladding for double-height lobbies",
      "Elastomeric liquid waterproofing membrane in all wet zones",
      "Diamond grinding, honing, crystallization & penetrating sealer",
    ],
  },
  {
    id: "custom-millwork",
    slug: "Custom Millwork & Joinery",
    title: "Custom Millwork, Doors & Cabinetry",
    titleAm: "የእንጨት ስራ፣ በሮች እና ካቢኔቶች",
    tagline: "Architectural fluted panels, solid-core doors & bespoke kitchens.",
    taglineAm: "ብጁ የእንጨት ፓነሎች፣ በሮች እና ኪችን ካቢኔቶች",
    description:
      "Precision CNC-fabricated hardwood veneer paneling, acoustic timber slats, full-height flush doors with concealed hinges, and modular wardrobes engineered in our workshop.",
    unitLabel: "pcs / m²",
    image: "/images/hero-finishing.jpg",
    imagePos: "object-right",
    leadTime: "3–6 weeks",
    qaCheck: "Laser site templating, moisture meter check (<10%) & 2K finish test",
    specs: [
      "Kiln-dried hardwood veneer & high-moisture-resistant substrates",
      "European soft-close concealed hinges & magnetic door locks",
      "Multi-coat 2K polyurethane matte and satin UV clear coats",
      "Laser room templating prior to off-site workshop fabrication",
    ],
  },
  {
    id: "coatings-epoxy",
    slug: "Architectural Paint & Epoxy",
    title: "Architectural Painting, Stucco & Epoxy",
    titleAm: "የግድግዳ ቀለም፣ ስቱኮ እና ኢፖክሲ",
    tagline: "Level-5 skim plastering, Venetian stucco & seamless resin floors.",
    taglineAm: "ደረጃ-5 ፕላስተር፣ ጌጣጌጥ ቀለም እና ኢፖክሲ ወለል",
    description:
      "Vacuum-assisted dust-free sanding over triple skim coats, low-VOC washable architectural paints, artisanal Venetian lime plaster walls, and industrial/showroom epoxy systems.",
    unitLabel: "m²",
    image: "/images/craft-stone.jpg",
    imagePos: "object-left",
    leadTime: "1–3 weeks",
    qaCheck: "Raking-light Level-5 surface check & DFT film thickness test",
    specs: [
      "3-coat alkali-resistant sealer + fine acrylic polymer putty",
      "Low-VOC scrubbable matte, velvet & eggshell architectural finishes",
      "Italian Venetian stucco, travertino texture & microcement wet walls",
      "Moisture-barrier primer + self-leveling polyurethane/epoxy floors",
    ],
  },
  {
    id: "glazing-partitions",
    slug: "Aluminum Glazing & Partitions",
    title: "Curtain Wall, Aluminum & Glass Fit-Out",
    titleAm: "የአሉሚኒየም እና የመስታወት ስራዎች",
    tagline: "Thermal-break frames, frameless glass doors & acoustic offices.",
    taglineAm: "ድምፅ መከላከያ መስታወት እና አሉሚኒየም ክፍፍል",
    description:
      "Structural aluminum facades, double-glazed low-E curtain walls, STC-rated demountable glass partitions for corporate suites, and stainless steel balustrades.",
    unitLabel: "m²",
    image: "/images/craft-glazing.jpg",
    imagePos: "object-center",
    leadTime: "3–6 weeks",
    qaCheck: "Plumb-line laser check, acoustic seal check & hose water-tight test",
    specs: [
      "Powder-coated & anodized thermal-break aluminum profiles",
      "10mm–12mm tempered & laminated acoustic safety glass",
      "EPDM weather gaskets & Dorma-grade hydraulic patch fittings",
      "Clean junction detailing to drywall & suspended ceiling tracks",
    ],
  },
  {
    id: "mep-second-fix",
    slug: "MEP Second-Fix & Smart Lighting",
    title: "MEP Second-Fix, Lighting & Sanitary",
    titleAm: "ኤሌክትሪክ፣ መብራት እና ሳኒተሪ ፊቲንግ",
    tagline: "Architectural lighting scenes, luxury sanitary & HVAC grilles.",
    taglineAm: "ዘመናዊ መብራት፣ ሳኒተሪ እና ኤሲ ግሪል ገጠማ",
    description:
      "Coordinated second-fix installation for architectural downlights, DALI dimming scenes, linear slot HVAC diffusers, concealed cistern frames, and designer brassware.",
    unitLabel: "lot / pcs",
    image: "/images/craft-joinery.jpg",
    imagePos: "object-center",
    leadTime: "1–3 weeks",
    qaCheck: "Megger insulation test, Lux meter check & 6-bar pressure hold test",
    specs: [
      "CRI 90+ anti-glare architectural downlights & linear profiles",
      "Concealed tank framing & pressure-tested sanitary manifolds",
      "Plenum-aligned linear slot HVAC diffusers in gypsum ceilings",
      "Commissioned handover certificates & as-built fixture schedule",
    ],
  },
];

export const PORTFOLIO_PROJECTS: PortfolioProject[] = [
  {
    id: "bole-executive-hq",
    title: "Bole Atlas Corporate Headquarters",
    clientType: "Financial & Corporate Institution",
    sector: "Commercial",
    location: "Bole Atlas, Addis Ababa",
    areaSqm: 2450,
    duration: "14 Weeks",
    year: "2026",
    image: "/images/hero-atrium.jpg",
    gallery: ["/images/hero-atrium.jpg", "/images/craft-glazing.jpg", "/images/craft-stone.jpg", "/images/craft-joinery.jpg"],
    imagePos: "object-center",
    summary:
      "Turnkey interior finishing across four executive floors featuring honed travertine lobby floors, fluted walnut wall paneling, recessed cove ceilings, and acoustic glazing.",
    challenge:
      "Delivering four active corporate floors on a compressed 14-week handover schedule while maintaining acoustic isolation between executive boardrooms.",
    deliverables: [
      "1,900 m² honed travertine & rectified porcelain installation",
      "Custom CNC fluted walnut reception desk & acoustic wall slats",
      "Double-glazed matte black aluminum partitions (STC 44)",
      "Integrated linear LED ceiling coves & DALI dimming scenes",
    ],
    scopes: ["Travertine Flooring", "Fluted Walnut Millwork", "Glazing Partitions", "MEP Second-Fix"],
  },
  {
    id: "kazanchis-sky-residences",
    title: "Kazanchis Penthouse & Spa Fit-Out",
    clientType: "Private Residential Developer",
    sector: "Residential",
    location: "Kazanchis, Addis Ababa",
    areaSqm: 680,
    duration: "10 Weeks",
    year: "2026",
    image: "/images/craft-stone.jpg",
    gallery: ["/images/craft-stone.jpg", "/images/hero-finishing.jpg", "/images/craft-joinery.jpg"],
    imagePos: "object-center",
    summary:
      "Bookmatched Calacatta marble bathrooms, brushed brass inlays, floating custom stone vanities, Level-5 Venetian plastering, and warm architectural lighting.",
    challenge:
      "Precision dry-lay bookmatching across 3.2m continuous slab heights with hidden access panels and zero visible grout lines.",
    deliverables: [
      "Dry-laid bookmatched Calacatta wall slabs with mitered returns",
      "Custom floating marble vanities & PVD brushed brass profiles",
      "Level-5 acrylic skim coat + Venetian lime plaster feature walls",
      "Concealed sanitary cisterns & multi-zone warm cove lighting",
    ],
    scopes: ["Bookmatched Marble", "Venetian Stucco", "Custom Cabinetry", "Smart Lighting"],
  },
  {
    id: "meskel-boutique-lounge",
    title: "Meskel Executive Lounge & Suites",
    clientType: "Hospitality Group",
    sector: "Hospitality",
    location: "Meskel Square, Addis Ababa",
    areaSqm: 1320,
    duration: "12 Weeks",
    year: "2025",
    image: "/images/craft-joinery.jpg",
    gallery: ["/images/craft-joinery.jpg", "/images/hero-finishing.jpg", "/images/craft-stone.jpg"],
    imagePos: "object-center",
    summary:
      "Sculptural perforated acoustic gypsum ceilings, bespoke oak reception millwork, demountable glass suites, and seamless high-traffic porcelain & epoxy surfaces.",
    challenge:
      "Combining acoustic absorption for a busy 120-seat executive lounge with monolithic curved ceiling geometry and heavy-duty service zones.",
    deliverables: [
      "Perforated acoustic gypsum coffered ceiling + mineral wool backing",
      "Bespoke oak service credenzas & solid-core acoustic doors",
      "High-traffic slip-rated porcelain lobby & kitchen epoxy flooring",
      "Linear slot HVAC diffusers concealed inside perimeter shadow gaps",
    ],
    scopes: ["Acoustic Gypsum", "Bespoke Oak Joinery", "Porcelain Slabs", "Epoxy Flooring"],
  },
  {
    id: "sarbet-diplomatic-villa",
    title: "Old Airport Ambassadorial Residence",
    clientType: "Private Diplomatic Residence",
    sector: "Residential",
    location: "Old Airport, Addis Ababa",
    areaSqm: 940,
    duration: "16 Weeks",
    year: "2025",
    image: "/images/craft-glazing.jpg",
    gallery: ["/images/craft-glazing.jpg", "/images/hero-atrium.jpg", "/images/craft-stone.jpg"],
    imagePos: "object-center",
    summary:
      "Full interior and courtyard stone renovation with thermal-break aluminum garden glazing, solid oak staircases, and high-security acoustic door sets.",
    challenge:
      "Upgrading shell-and-core masonry to diplomatic thermal and acoustic standards with zero interruption to exterior landscaping.",
    deliverables: [
      "Thermal-break low-E aluminum sliding walls overlooking courtyard",
      "Honed limestone reception halls & engineered oak bedroom floors",
      "Solid-core acoustic doors with concealed Swiss hinges",
      "Complete damp-proof waterproofing & washable matte interiors",
    ],
    scopes: ["Thermal Glazing", "Hardwood & Stone", "Acoustic Doors", "Waterproofing"],
  },
  {
    id: "cmc-showroom-flagship",
    title: "Bole Medhanialem Design Gallery",
    clientType: "Commercial Retail Flagship",
    sector: "Commercial",
    location: "Bole Medhanialem, Addis Ababa",
    areaSqm: 810,
    duration: "8 Weeks",
    year: "2025",
    image: "/images/craft-stone.jpg",
    gallery: ["/images/craft-stone.jpg", "/images/craft-joinery.jpg"],
    imagePos: "object-right",
    summary:
      "Monolithic microcement display plinths, seamless polyurethane resin gallery floor, and track-integrated gallery ceiling lighting delivered in 8 weeks.",
    challenge:
      "Achieving a continuous joint-free exhibition floor capable of supporting heavy stone display islands within a rapid retail launch window.",
    deliverables: [
      "810 m² self-leveling matte polyurethane gallery flooring",
      "Suspended drywall lighting troughs with CRI 95 gallery tracks",
      "Microcement sculptural reception desk & concealed storage",
      "Frameless tempered storefront glazing with spider fittings",
    ],
    scopes: ["Seamless Resin Floor", "Microcement", "Storefront Glazing", "Track Lighting"],
  },
  {
    id: "bishoftu-resort-pavilion",
    title: "Lakeside Boutique Pavilion & Dining",
    clientType: "Hospitality Resort",
    sector: "Hospitality",
    location: "Bishoftu",
    areaSqm: 1580,
    duration: "15 Weeks",
    year: "2025",
    image: "/images/craft-joinery.jpg",
    gallery: ["/images/craft-joinery.jpg", "/images/craft-stone.jpg", "/images/hero-finishing.jpg"],
    imagePos: "object-right",
    summary:
      "Humidity-resistant marine-grade timber millwork, textured travertino plaster walls, natural basalt terrace paving, and bespoke suite bathrooms.",
    challenge:
      "Selecting and sealing natural stone and timber finishes built to withstand lakeside humidity and high seasonal guest turnover.",
    deliverables: [
      "Marine-grade HMR timber slatted ceilings & suite wardrobes",
      "Hand-troweled mineral travertino exterior & atrium finishes",
      "Flamed anti-slip basalt pool deck & suite wet-room tiling",
      "Warm architectural facade & pathway lighting commissioning",
    ],
    scopes: ["Marine Timber Millwork", "Basalt Stone", "Mineral Plaster", "Outdoor Lighting"],
  },
];

export const FINISH_TIERS: FinishTier[] = [
  {
    id: "commercial",
    name: "Commercial Fit-Out",
    subtitle: "Corporate Offices, Banks, Clinics & Showrooms",
    rateRange: "Transparent Unit-Rate BOQ",
    idealFor: "Multi-floor workspaces needing acoustic privacy, durability & rapid handover.",
    specsTable: [
      { trade: "Flooring", detail: "60×120 rectified porcelain / heavy-duty epoxy" },
      { trade: "Ceilings", detail: "Moisture/acoustic gypsum + perimeter shadow gap" },
      { trade: "Partitions", detail: "10mm–12mm tempered acoustic glass & drywalls" },
      { trade: "Lighting & MEP", detail: "CRI 90+ linear LED & plenum HVAC diffusers" },
    ],
    highlights: [
      "60×60 / 60×120 rectified porcelain floor tiling with epoxy grout",
      "Acoustic mineral & moisture-rated gypsum ceilings",
      "Level-4 skim coat + scrubbable matte architectural paint",
      "Tempered glass office partitions & linear LED strips",
    ],
  },
  {
    id: "executive",
    name: "Executive Residence",
    subtitle: "Modern Villas, Duplexes & High-Rise Apartments",
    rateRange: "Itemized Material + Labor BOQ",
    idealFor: "Homeowners & developers demanding clean architectural lines & custom joinery.",
    specsTable: [
      { trade: "Flooring & Stairs", detail: "Sintered slabs, granite stairs & wood parquets" },
      { trade: "Walls & Ceilings", detail: "Level-5 skim plaster + recessed LED coves" },
      { trade: "Joinery", detail: "Solid-core veneer doors & modular kitchens" },
      { trade: "Wet Areas", detail: "Elastomeric waterproofing + concealed cisterns" },
    ],
    highlights: [
      "Granite staircases, large-format slabs & engineered parquets",
      "Concealed curtain pelmets & multi-level ceiling coves",
      "Custom veneer flush doors & modular kitchen cabinetry",
      "Branded sanitary ware installation & full wet-area sealing",
    ],
  },
  {
    id: "luxury",
    name: "Luxury Flagship / Hospitality",
    subtitle: "Penthouses, Boutiques, Hotels & Diplomatic Suites",
    rateRange: "Full Turnkey + Dedicated QS",
    idealFor: "Signature properties requiring imported marble, bespoke CNC wood & smart automation.",
    specsTable: [
      { trade: "Stonework", detail: "Bookmatched Calacatta marble + brass inlays" },
      { trade: "Millwork", detail: "CNC fluted hardwood panels & UV 2K finishes" },
      { trade: "Surfaces", detail: "Venetian lime stucco & seamless microcement" },
      { trade: "Smart Controls", detail: "DALI architectural lighting scenes & acoustic baffles" },
    ],
    highlights: [
      "Bookmatched natural marble & brushed brass trim inlays",
      "Fluted solid-wood architectural paneling & CNC joinery",
      "Microcement wet rooms & Italian Venetian stucco walls",
      "DALI smart lighting scenes & perforated acoustic ceilings",
    ],
  },
];

export const CLIENT_TESTIMONIALS: Testimonial[] = [
  {
    quote:
      "Having one contractor handle gypsum, travertine, custom walnut joinery, and second-fix lighting under a single itemized BOQ eliminated the coordination chaos we faced on earlier buildings.",
    author: "Eng. Tesfaye Haile",
    role: "Development Director",
    project: "Bole Atlas Corporate HQ (2,450 m²)",
  },
  {
    quote:
      "Their dry-lay marble mockups and milestone inspection reports let us verify every corner before certifying each IPC. Zero lippage and delivered four days ahead of schedule.",
    author: "Sara Mekonnen",
    role: "Lead Interior Architect",
    project: "Kazanchis Penthouse Residences",
  },
  {
    quote:
      "Material vs labor cost transparency and fast variation estimates kept our fit-out within 1.5% of our target budget from mobilization to final handover.",
    author: "Dawit Abebe",
    role: "Managing Partner",
    project: "Meskel Executive Lounge",
  },
];

export const FINISHING_FAQS: FAQItem[] = [
  {
    q: "Do you handle full Supply-and-Apply turnkey finishing or Labor-Only installation?",
    a: "We offer both models. On turnkey engagements we procure and warranty all finishing materials (stone, adhesives, gypsum, timber, paints, glazing, sanitary fittings) backed by sample boards. If you have already procured imported slabs or fixtures, we execute on a transparent unit-rate Labor & Consumables BOQ.",
  },
  {
    q: "How do site surveys, BOQs, and variation orders work?",
    a: "After an on-site laser measurement, our Quantity Surveyors issue a room-by-room Bill of Quantities organized by trade section. Any design variation during construction is priced cleanly using the agreed catalog rates for written approval before site work proceeds.",
  },
  {
    q: "How are milestone payments and retention structured?",
    a: "Progress billing is tied to physical completion stages (Interim Payment Certificates — IPCs) rather than arbitrary dates. Standard commercial contracts hold 5%–10% retention until defect-free practical completion and snag sign-off.",
  },
  {
    q: "What warranty covers your workmanship after handover?",
    a: "All structural gypsum framing, waterproofing membranes, ceramic/stone adhesion, joinery hardware alignment, and interior coatings carry a documented workmanship defect liability warranty backed by as-built commissioning records.",
  },
];

export const DEFAULT_WEBSITE_CMS: WebsiteCMSData = {
  branding: {
    site_name: "Const PMS",
    tagline: "Architectural Finishing",
    phone: "+251 11 667 4820",
    email: "projects@constpms.com",
    address: "Bole Medhanialem, Addis Ababa, Ethiopia",
    hours: "Mon – Sat · 8:30 AM – 5:30 PM",
    footer_bio:
      "Turnkey architectural finishing specialists delivering stone, gypsum, millwork, glazing, and second-fix MEP fit-outs backed by transparent BOQ estimating.",
    footer_bio_am:
      "ለንግድ እና ለመኖሪያ ህንጻዎች ዘመናዊ የውስጥና የውጭ የማጠናቀቂያ (Finishing) ስራዎችን በግልጽ BOQ እና በወቅታዊ IPC ክፍያ እናከናውናለን።",
    warranty_badge: "Licensed Interior & Exterior Finishing Contractor · 5-Year Workmanship Warranty",
  },
  hero: {
    badge: "Turnkey Architectural & Interior Finishing Contractor",
    badge_am: "ዘመናዊ የግንባታ ማጠናቀቂያ (Finishing) እና የውስጥ ዲዛይን ትግበራ",
    title_start: "Crafted Surfaces.",
    title_highlight: "Engineered",
    title_end: "Handovers.",
    title_am: "ህንጻዎን ወደ ላቀ ውበት እና ጥራት እንቀይራለን።",
    subtitle:
      "We transform shell buildings into enduring commercial headquarters, residences, and hospitality landmarks — unified under one accountable engineering team.",
    subtitle_am:
      "የማርብል፣ የጂፕሰም፣ የእንጨት ስራ፣ የአሉሚኒየም እና የኤምኢፒ የማጠናቀቂያ ስራዎችን በግልጽ BOQ እና በወቅታዊ ርክክብ እንሰራለን።",
    cta_primary: "Schedule Free Site Survey",
    cta_secondary: "Explore Portfolio",
    hero_image: "/images/hero-atrium.jpg",
    stats: [
      { value: "12+ Yrs", label: "Architectural Finishing Pedigree", accent: "white" },
      { value: "140+", label: "Commercial & Villa Handovers", accent: "primary" },
      { value: "28 Crews", label: "In-House Stone, Gypsum & Joinery", accent: "white" },
      { value: "5-Year", label: "Backed Defect Liability Warranty", accent: "emerald" },
    ],
  },
  about: {
    eyebrow: "Why Choose Us",
    title: "Replacing Fragmented Subcontractors With Disciplined Craftsmanship.",
    description:
      "The final 35% of any build defines how people experience your property for decades — yet finishing is where timelines slip when tiling, gypsum, joinery, and lighting teams operate in silos. Our Quantity Surveyors and Site Engineers sequence every trade cleanly on one master schedule.",
    image: "/images/craft-stone.jpg",
    badge_title: "Single-Point Accountability",
    badge_subtitle: "One contract · Itemized BOQ · Verified IPC milestones",
    highlights: [
      "Laser-measured room take-offs",
      "Approved physical material mockups",
      "Zero hidden contractor markups",
      "Live client portal progress access",
    ],
    banner_title: "Engineering Discipline Meets Architectural Craft",
    banner_description:
      "Most construction budgets over-run during the finishing stage due to uncoordinated trades, imprecise take-offs, and unverified billing. We unite dedicated Site Engineers, Quantity Surveyors, and specialized finishing crews under one roof.",
    qa_gates: [
      {
        gate: "Gate 01 · Pre-Start",
        checks: ["Plumb & screed level checks", "Moisture & waterproofing flood test", "Approved physical sample board"],
      },
      {
        gate: "Gate 02 · In-Process",
        checks: ["Galvanized framing spacing check", "Adhesive open-time & back-buttering", "Laser datum lighting alignment"],
      },
      {
        gate: "Gate 03 · Handover",
        checks: ["Raking-light Level-5 paint check", "6-bar sanitary manifold test", "Snag list zeroing & key handover"],
      },
    ],
  },
  services: FINISHING_SERVICES,
  portfolio: PORTFOLIO_PROJECTS,
  tiers: FINISH_TIERS,
  testimonials: CLIENT_TESTIMONIALS,
  faqs: FINISHING_FAQS,
  cta_banner: {
    eyebrow: "Start Your Finishing Package",
    title: "Ready for an Accurate, Itemized BOQ From Our Engineering Desk?",
    description:
      "Book an on-site measurement or sign in to the Project Portal to inspect active BOQs, site schedules, and milestone billing.",
    primary_label: "Book Free Site Survey",
    secondary_label: "Client & Team Portal",
  },
};

export function getProjectGallery(project: PortfolioProject): string[] {
  const list = [
    ...(project.image ? [project.image] : []),
    ...((project.gallery || []).filter((img) => Boolean(img && img.trim()))),
  ];
  return Array.from(new Set(list));
}

export const DEFAULT_WEBSITE_CMS_AM: WebsiteCMSData = {
  branding: {
    site_name: "ኮንስት ፊኒሺንግ",
    tagline: "የህንጻ ማጠናቀቂያ",
    phone: "+251 11 667 4820",
    email: "projects@timworkfinishing.com",
    address: "ቦሌ መድኃኔዓለም፣ አዲስ አበባ፣ ኢትዮጵያ",
    hours: "ሰኞ – ቅዳሜ · ከ2:30 – 11:30 ሰዓት",
    footer_bio:
      "ለንግድ እና ለመኖሪያ ህንጻዎች ዘመናዊ የውስጥና የውጭ የማጠናቀቂያ ስራዎችን በግልጽ BOQ እና በወቅታዊ ርክክብ እናከናውናለን።",
    footer_bio_am:
      "ለንግድ እና ለመኖሪያ ህንጻዎች ዘመናዊ የውስጥና የውጭ የማጠናቀቂያ ስራዎችን በግልጽ BOQ እና በወቅታዊ ርክክብ እናከናውናለን።",
    warranty_badge: "ፈቃድ ያለው የውስጥ እና የውጭ ማጠናቀቂያ ተቋራጭ · የ5-ዓመት የስራ ጥራት ዋስትና",
  },
  hero: {
    badge: "ሙሉ የህንጻ ማጠናቀቂያ እና የውስጥ ዲዛይን ተቋራጭ",
    badge_am: "ሙሉ የህንጻ ማጠናቀቂያ እና የውስጥ ዲዛይን ተቋራጭ",
    title_start: "ጥራት ያለው",
    title_highlight: "ማጠናቀቂያ",
    title_end: "በምህንድስና ትክክለኛነት።",
    title_am: "ህንጻዎን ወደ ላቀ ውበት እና ጥራት እንቀይራለን።",
    subtitle:
      "የንግድ ዋና መሥሪያ ቤቶችን፣ ዘመናዊ መኖሪያ ቤቶችን እና ሆቴሎችን ከመሠረታዊ ግንባታ ወደ ሙሉ ውበት እና ዘላቂነት እንቀይራለን።",
    subtitle_am:
      "የማርብል፣ የጂፕሰም፣ የእንጨት ስራ፣ የአሉሚኒየም እና የኤምኢፒ የማጠናቀቂያ ስራዎችን በግልጽ BOQ እና በወቅታዊ ርክክብ እንሰራለን።",
    cta_primary: "ነጻ የሳይት ጥናት ይያዙ",
    cta_secondary: "የሰራናቸው ፕሮጀክቶች",
    hero_image: "/images/hero-atrium.jpg",
    stats: [
      { value: "12+ ዓመት", label: "የህንጻ ማጠናቀቂያ ልምድ", accent: "white" },
      { value: "140+", label: "የተጠናቀቁ ንግድ እና መኖሪያ ህንጻዎች", accent: "primary" },
      { value: "28 ቡድን", label: "ባለሙያ የድንጋይ፣ ጂፕሰም እና እንጨት ሰራተኞች", accent: "white" },
      { value: "5-ዓመት", label: "የተረጋገጠ የስራ ጥራት ዋስትና", accent: "emerald" },
    ],
  },
  about: {
    eyebrow: "ለምን እኛን ይመርጣሉ",
    title: "የተበታተኑ ስራዎችን በአንድ ባለሙያ የምህንድስና ቡድን እንተካለን።",
    description:
      "የአንድ ህንጻ ውበትና ዘላቂነት የሚወሰነው በማጠናቀቂያ ደረጃ ላይ ነው። ነገር ግን የንጣፍ፣ የጂፕሰም፣ የእንጨት እና የመብራት ስራዎች ተለያይተው ሲሰሩ ጊዜና ወጪ ይባክናል። የእኛ የመሃንዲሶች እና የQS ቡድን ሁሉንም ስራዎች በአንድ የጊዜ ሰሌዳ በጥራት ያቀናጃል።",
    image: "/images/craft-stone.jpg",
    badge_title: "አንድ የሃላፊነት ማዕከል",
    badge_subtitle: "አንድ ውል · ግልጽ BOQ · የተረጋገጠ IPC ክፍያ",
    highlights: [
      "በሌዘር የተለካ ትክክለኛ የክፍል መለኪያ",
      "ቀድመው የሚጸድቁ የእቃ ናሙናዎች",
      "ምንም የተደበቀ ተጨማሪ ዋጋ የለም",
      "በፖርታል የቀጥታ የስራ ሂደት ክትትል",
    ],
    banner_title: "የምህንድስና ስርዓት ከላቀ የእጅ ጥበብ ጋር",
    banner_description:
      "አብዛኞቹ የግንባታ ወጪዎች የሚጨምሩት በማጠናቀቂያ ወቅት ባልተቀናጀ ስራ ምክንያት ነው። እኛ የሳይት መሃንዲሶችን፣ የQS ባለሙያዎችን እና የማጠናቀቂያ ቡድኖችን በአንድ ጣሪያ ስር እናስተባብራለን።",
    qa_gates: [
      {
        gate: "ደረጃ 01 · ከስራ በፊት",
        checks: ["የግድግዳ እና ወለል ልኬት ፍተሻ", "የእርጥበት እና የውሃ መከላከያ ሙከራ", "የጸደቀ የእቃ ናሙና ቦርድ"],
      },
      {
        gate: "ደረጃ 02 · በስራ ሂደት",
        checks: ["የብረት ፍሬም ክፍተት ፍተሻ", "የማጣበቂያ እና የግድግዳ ዝግጅት", "በሌዘር የተስተካከለ የመብራት መስመር"],
      },
      {
        gate: "ደረጃ 03 · ርክክብ",
        checks: ["ደረጃ-5 የቀለም እና ገጽታ ፍተሻ", "የ6-ባር የውሃ መስመር ግፊት ሙከራ", "ጉድለት አልባ ፍተሻ እና የቁልፍ ርክክብ"],
      },
    ],
  },
  services: [
    {
      ...FINISHING_SERVICES[0],
      title: "ጂፕሰም፣ ፒኦፒ እና የአኮስቲክ ጣሪያ ስራዎች",
      tagline: "ዘመናዊ የጣሪያ ዲዛይን፣ ሻዶው ጋፕ እና የተደበቀ መብራት።",
      description: "እርጥበት እና ድምፅ መከላከያ የጂፕሰም ጣሪያዎች በጋልቫናይዝድ ፍሬም እና በተደበቀ LED መብራት በሌዘር ተለክተው ይሰራሉ።",
      unitLabel: "ሜ²",
      leadTime: "ከ2–4 ሳምንት / ወለል",
      qaCheck: "±1.5ሚሜ የሌዘር ደረጃ ፍተሻ እና የመዳረሻ በሮች ቁጥጥር",
      specs: [
        "12.5ሚሜ እና 15ሚሜ እርጥበትና እሳት መከላከያ ቦርድ",
        "ጋልቫናይዝድ ፍሬም እና የአሉሚኒየም ሻዶው-ጋፕ ጠርዞች",
        "ድምፅ የሚቀንስ ሮክውል እና የአኮስቲክ ፓነሎች",
        "ለተደበቁ የLED መብራቶች የተዘጋጀ ቻናል",
      ],
    },
    {
      ...FINISHING_SERVICES[1],
      title: "ማርብል፣ ግራናይት እና ፖርሴሊን ንጣፍ",
      tagline: "ትክክለኛ የድንጋይ ንጣፍ፣ ኢፖክሲ ግራውት እና ፖሊሽ።",
      description: "ከፍተኛ ጥንካሬ ባላቸው C2TE S1 ማጣበቂያዎች፣ የሌቭሊንግ ክሊፖች እና እድፍ መከላከያ ኢፖክሲ ግራውት ያለ ምንም ከፍታ ልዩነት ይነጠፋል።",
      unitLabel: "ሜ²",
      leadTime: "ከ2–5 ሳምንት",
      qaCheck: "የክፍተት ድምፅ ፍተሻ፣ የውሃ ሙከራ እና የዳይመንድ ፖሊሽ",
      specs: [
        "ትላልቅ ፖርሴሊን ስላቦች፣ ትራቨርቲን እና የጣሊያን ማርብል",
        "ለከፍተኛ ግድግዳዎች የሜካኒካል ስቴንለስ ስቲል መያዣ",
        "በሁሉም እርጥብ ቦታዎች የውሃ መከላከያ ሽፋን",
        "የዳይመንድ መጥረጊያ፣ ክሪስታላይዜሽን እና ሲለር",
      ],
    },
    {
      ...FINISHING_SERVICES[2],
      title: "ብጁ የእንጨት ስራ፣ በሮች እና ካቢኔቶች",
      tagline: "የግድግዳ ፓነሎች፣ ጠንካራ በሮች እና ዘመናዊ ኪችን ካቢኔቶች።",
      description: "በCNC የተቀረጹ የእንጨት ፓነሎች፣ ድምፅ የሚቀንሱ የእንጨት ስላቶች፣ የተደበቁ ማንጠልጠያ ያላቸው በሮች እና ቁምሳጥኖች በወርክሾፓችን ይዘጋጃሉ።",
      unitLabel: "በቁጥር / ሜ²",
      leadTime: "ከ3–6 ሳምንት",
      qaCheck: "በሳይት ሌዘር ልኬት፣ የእርጥበት መጠን (<10%) እና የ2K ቀለም ፍተሻ",
      specs: [
        "በምድጃ የደረቀ ቬኒር እና እርጥበት መቋቋሚያ HMR ቦርድ",
        "ቀስ ብለው የሚዘጉ የአውሮፓ የተደበቁ ማንጠልጠያዎች",
        "ባለብዙ ንብርብር 2K ፖሊዩሬቴን ማት እና ሳቲን ቀለም",
        "ከመመረቱ በፊት በሳይት ላይ የሌዘር ልኬት",
      ],
    },
    {
      ...FINISHING_SERVICES[3],
      title: "የግድግዳ ቀለም፣ ስቱኮ እና ኢፖክሲ ወለል",
      tagline: "ደረጃ-5 ስኪም ፕላስተር፣ ቬኔሺያን ስቱኮ እና ኢፖክሲ ወለል።",
      description: "አቧራ አልባ መጥረጊያ፣ የሚታጠቡ የውስጥ ቀለሞች፣ የቬኔሺያን ስቱኮ ዲዛይኖች እና ለኢንዱስትሪና ሾውሩም የሚሆኑ ኢፖክሲ ወለሎች።",
      unitLabel: "ሜ²",
      leadTime: "ከ1–3 ሳምንት",
      qaCheck: "በጎን መብራት ደረጃ-5 የግድግዳ ንጽህና እና ውፍረት ፍተሻ",
      specs: [
        "3-ንብርብር አልካሊ መከላከያ ፕራይመር + አክሪሊክ ፑቲ",
        "ሽታ የሌላቸው እና የሚታጠቡ ማት እና ቬልቬት ቀለሞች",
        "የጣሊያን ቬኔሺያን ስቱኮ፣ ትራቨርቲኖ እና ማይክሮሲሚንት",
        "እርጥበት መከላከያ ፕራይመር + ራስ-ሰር ኢፖክሲ ወለል",
      ],
    },
    {
      ...FINISHING_SERVICES[4],
      title: "ከርተን ዎል፣ አሉሚኒየም እና የመስታወት ስራዎች",
      tagline: "ቴርማል-ብሬክ ፍሬም፣ ፍሬም አልባ በሮች እና የቢሮ ክፍፍሎች።",
      description: "ዘመናዊ የአሉሚኒየም ፋሳዶች፣ ድርብ መስታወት ያላቸው ከርተን ዎሎች፣ ድምፅ የሚከለክሉ የቢሮ መስታወት ክፍፍሎች እና የበረንዳ መደገፊያዎች።",
      unitLabel: "ሜ²",
      leadTime: "ከ3–6 ሳምንት",
      qaCheck: "በሌዘር ቀጥታነት፣ የድምፅ መከላከያ እና የውሃ ማፍሰስ ሙከራ",
      specs: [
        "በዱቄት የተቀቡ እና አኖዳይዝድ ቴርማል-ብሬክ አሉሚኒየም",
        "10ሚሜ–12ሚሜ ቴምፐርድ እና ላሚኔትድ ደህንነቱ የተጠበቀ መስታወት",
        "EPDM የአየር መከላከያ ላስቲክ እና ዶርማ-ደረጃ ሃርድዌር",
        "ከጂፕሰም እና ጣሪያ ጋር ንጹህ መገጣጠሚያ",
      ],
    },
    {
      ...FINISHING_SERVICES[5],
      title: "ኤምኢፒ ሰከንድ-ፊክስ፣ ዘመናዊ መብራት እና ሳኒተሪ",
      tagline: "የስነ-ህንጻ መብራቶች፣ የቅንጦት ሳኒተሪ እና የኤሲ ግሪሎች።",
      description: "የመጨረሻ የኤሌክትሪክ እና የውሃ ዕቃዎች ገጠማ፣ የDALI መብራት መቆጣጠሪያዎች፣ የተደበቁ የመጸዳጃ ታንኮች እና የአየር ማቀዝቀዣ ግሪሎች።",
      unitLabel: "ሎት / በቁጥር",
      leadTime: "ከ1–3 ሳምንት",
      qaCheck: "የኤሌክትሪክ ኢንሱሌሽን ሙከራ፣ የብርሃን ልኬት እና የ6-ባር ግፊት ሙከራ",
      specs: [
        "CRI 90+ ዓይን የማያደክሙ የውስጥ መብራቶች እና ስትሪፖች",
        "የተደበቁ ታንኮች እና በግፊት የተፈተሹ የውሃ ማከፋፈያዎች",
        "ከጂፕሰም ጣሪያ ጋር የተስተካከሉ የኤሲ ግሪሎች",
        "ሙሉ የፍተሻ ሰርተፊኬት እና የአዝ-ቢልት ሰነድ ርክክብ",
      ],
    },
  ],
  portfolio: [
    {
      ...PORTFOLIO_PROJECTS[0],
      title: "ቦሌ አትላስ የኮርፖሬት ዋና መሥሪያ ቤት",
      clientType: "የፋይናንስ እና የንግድ ተቋም",
      location: "ቦሌ አትላስ፣ አዲስ አበባ",
      duration: "14 ሳምንታት",
      summary: "በአራት ወለሎች ላይ የተከናወነ ሙሉ የውስጥ ማጠናቀቂያ፤ የትራቨርቲን ወለል፣ የዋልነት እንጨት ግድግዳ፣ የተደበቀ የጣሪያ መብራት እና ድምፅ መከላከያ መስታወት።",
      challenge: "አራት የቢሮ ወለሎችን በ14 ሳምንታት ውስጥ በከፍተኛ የድምፅ መከላከያ ደረጃ ማጠናቀቅ።",
      deliverables: [
        "1,900 ሜ² ትራቨርቲን እና ፖርሴሊን ንጣፍ",
        "ብጁ CNC የዋልነት እንጨት መቀበያ እና ግድግዳ",
        "ድርብ መስታወት ያለው ጥቁር አሉሚኒየም ክፍፍል (STC 44)",
        "የተቀናጀ LED የጣሪያ መብራት እና DALI ቁጥጥር",
      ],
      scopes: ["ትራቨርቲን ወለል", "ዋልነት እንጨት ስራ", "መስታወት ክፍፍል", "MEP ገጠማ"],
    },
    {
      ...PORTFOLIO_PROJECTS[1],
      title: "ካዛንቺስ ፔንትሃውስ እና ስፓ ማጠናቀቂያ",
      clientType: "የግል መኖሪያ ቤት ገንቢ",
      location: "ካዛንቺስ፣ አዲስ አበባ",
      duration: "10 ሳምንታት",
      summary: "የካላካታ ማርብል መታጠቢያ ቤቶች፣ የብራስ መስመሮች፣ ተንሳፋፊ የድንጋይ ቫኒቲዎች እና የጣሊያን ቬኔሺያን ስቱኮ ግድግዳዎች።",
      challenge: "3.2 ሜትር ቁመት ያላቸውን የማርብል ስላቦች ያለ ምንም የሚታይ መገጣጠሚያ በትክክል መግጠም።",
      deliverables: [
        "በቅድሚያ ተመርጦ የተገጠመ ቡክ-ማችድ ማርብል ግድግዳ",
        "ብጁ የድንጋይ ቫኒቲ እና የብራስ መገጣጠሚያ",
        "ደረጃ-5 ፕላስተር እና የቬኔሺያን ስቱኮ",
        "የተደበቁ ሳኒተሪዎች እና ሞቅ ያለ የመብራት ስርዓት",
      ],
      scopes: ["ማርብል ስላብ", "ቬኔሺያን ስቱኮ", "ብጁ ካቢኔት", "ዘመናዊ መብራት"],
    },
    {
      ...PORTFOLIO_PROJECTS[2],
      title: "መስቀል አደባባይ ኤግዚኪዩቲቭ ላውንጅ እና ስዊትስ",
      clientType: "የሆቴል እና መስተንግዶ ቡድን",
      location: "መስቀል አደባባይ፣ አዲስ አበባ",
      duration: "12 ሳምንታት",
      summary: "ድምፅ የሚቀንስ የጂፕሰም ጣሪያ፣ ብጁ የኦክ እንጨት ስራ፣ የመስታወት ክፍሎች እና ከፍተኛ ጥንካሬ ያለው ፖርሴሊን እና ኢፖክሲ ወለል።",
      challenge: "ለ120 እንግዶች የሚሆን ላውንጅ ድምፅ እንዳያስተጋባ በአኮስቲክ ጣሪያ እና ውብ ዲዛይን ማዋሃድ።",
      deliverables: [
        "የአኮስቲክ ጂፕሰም ጣሪያ ከሚነራል ውል ጋር",
        "ብጁ የኦክ እንጨት መቀበያ እና ጠንካራ በሮች",
        "የማያንሸራትት ፖርሴሊን እና የኩሽና ኢፖክሲ ወለል",
        "በጣሪያው ውስጥ የተደበቁ የኤሲ ግሪሎች",
      ],
      scopes: ["አኮስቲክ ጂፕሰም", "ኦክ እንጨት", "ፖርሴሊን", "ኢፖክሲ ወለል"],
    },
    {
      ...PORTFOLIO_PROJECTS[3],
      title: "ኦልድ ኤርፖርት የዲፕሎማቲክ መኖሪያ ቤት",
      clientType: "የግል ዲፕሎማቲክ መኖሪያ",
      location: "ኦልድ ኤርፖርት፣ አዲስ አበባ",
      duration: "16 ሳምንታት",
      summary: "ሙሉ የውስጥ እና የግቢ ድንጋይ እድሳት፤ ቴርማል-ብሬክ መስታወት፣ የኦክ ደረጃ እና ከፍተኛ ደህንነት ያላቸው በሮች።",
      challenge: "የውጪውን የአትክልት ስፍራ ሳይነካ ህንጻውን ወደ ዲፕሎማቲክ ደረጃ ማሳደግ።",
      deliverables: [
        "ወደ ግቢ የሚከፈት ቴርማል-ብሬክ አሉሚኒየም መስታወት",
        "የተወለወለ ላይምስቶን እና የኦክ እንጨት ወለል",
        "ድምፅ መከላከያ ጠንካራ በሮች ከስዊስ ማንጠልጠያ ጋር",
        "ሙሉ የውሃ መከላከያ እና የሚታጠብ ማት ቀለም",
      ],
      scopes: ["ቴርማል መስታወት", "ድንጋይ እና እንጨት", "አኮስቲክ በሮች", "ውሃ መከላከያ"],
    },
    {
      ...PORTFOLIO_PROJECTS[4],
      title: "ቦሌ መድኃኔዓለም ዲዛይን ጋለሪ",
      clientType: "የንግድ ማሳያ አዳራሽ",
      location: "ቦሌ መድኃኔዓለም፣ አዲስ አበባ",
      duration: "8 ሳምንታት",
      summary: "ያለ መገጣጠሚያ የተሰራ ማይክሮሲሚንት እና ፖሊዩሬቴን ሬዚን ወለል ከጋለሪ መብራት ጋር በ8 ሳምንታት የተጠናቀቀ።",
      challenge: "ከባድ የማሳያ ድንጋዮችን የሚሸከም መገጣጠሚያ የሌለው ወለል በአጭር ጊዜ ማጠናቀቅ።",
      deliverables: [
        "810 ሜ² ራስ-ሰር ፖሊዩሬቴን የጋለሪ ወለል",
        "የተንጠለጠለ የጋለሪ ትራክ መብራት (CRI 95)",
        "የማይክሮሲሚንት መቀበያ እና የተደበቀ መጋዘን",
        "ፍሬም አልባ የመስታወት የፊት ገጽታ",
      ],
      scopes: ["ሬዚን ወለል", "ማይክሮሲሚንት", "የፊት መስታወት", "ትራክ መብራት"],
    },
    {
      ...PORTFOLIO_PROJECTS[5],
      title: "ቢሾፍቱ ሪዞርት ፓቪሊዮን እና መመገቢያ",
      clientType: "የሆቴል እና ሪዞርት",
      location: "ቢሾፍቱ",
      duration: "15 ሳምንታት",
      summary: "እርጥበት የሚቋቋም የእንጨት ስራ፣ ትራቨርቲኖ ፕላስተር ግድግዳዎች፣ የባዛልት ድንጋይ ወለል እና ዘመናዊ መታጠቢያ ክፍሎች።",
      challenge: "ለሐይቅ ዳርቻ እርጥበት የሚቋቋሙ የተፈጥሮ ድንጋይና የእንጨት ቁሳቁሶችን መምረጥ እና መግጠም።",
      deliverables: [
        "እርጥበት መቋቋሚያ HMR የእንጨት ጣሪያ እና ቁምሳጥኖች",
        "በእጅ የተሰራ ትራቨርቲኖ የሚነራል ፕላስተር",
        "የማያንሸራትት የባዛልት ድንጋይ የውጪ ወለል",
        "የውጪ እና የአትክልት ስፍራ መብራት ገጠማ",
      ],
      scopes: ["እንጨት ስራ", "ባዛልት ድንጋይ", "ሚነራል ፕላስተር", "የውጪ መብራት"],
    },
  ],
  tiers: [
    {
      id: "commercial",
      name: "የንግድ ማጠናቀቂያ",
      subtitle: "ቢሮዎች፣ ባንኮች፣ ክሊኒኮች እና ማሳያ አዳራሾች",
      rateRange: "ግልጽ የአሃድ ዋጋ BOQ",
      idealFor: "የድምፅ መከላከያ፣ ጥንካሬ እና ፈጣን ርክክብ ለሚፈልጉ የስራ ቦታዎች።",
      specsTable: [
        { trade: "ወለል", detail: "60×120 ፖርሴሊን / ጠንካራ ኢፖክሲ" },
        { trade: "ጣሪያ", detail: "አኮስቲክ ጂፕሰም + ሻዶው ጋፕ" },
        { trade: "ክፍፍሎች", detail: "10ሚሜ–12ሚሜ ቴምፐርድ መስታወት እና ድራይዎል" },
        { trade: "መብራት እና MEP", detail: "CRI 90+ ሊኒየር LED እና የኤሲ ግሪል" },
      ],
      highlights: [
        "60×60 / 60×120 ፖርሴሊን ወለል ከኢፖክሲ ግራውት ጋር",
        "ድምፅ እና እርጥበት መከላከያ ጂፕሰም ጣሪያ",
        "ደረጃ-4 ፕላስተር እና የሚታጠብ የግድግዳ ቀለም",
        "የመስታወት የቢሮ ክፍፍሎች እና LED መብራቶች",
      ],
    },
    {
      id: "executive",
      name: "ዘመናዊ መኖሪያ ቤት",
      subtitle: "ቪላዎች፣ ዱፕሌክሶች እና አፓርታማዎች",
      rateRange: "ዝርዝር የእቃ + የእጅ ዋጋ BOQ",
      idealFor: "ንጹህ የስነ-ህንጻ ገጽታ እና ብጁ የእንጨት ስራ ለሚፈልጉ ባለቤቶች።",
      specsTable: [
        { trade: "ወለል እና ደረጃ", detail: "ስላቦች፣ የግራናይት ደረጃ እና የእንጨት ፓርኬ" },
        { trade: "ግድግዳ እና ጣሪያ", detail: "ደረጃ-5 ፕላስተር + የተደበቀ መብራት" },
        { trade: "የእንጨት ስራ", detail: "ጠንካራ የቬኒር በሮች እና ሞዱላር ኪችን" },
        { trade: "እርጥብ ቦታዎች", detail: "የውሃ መከላከያ ሽፋን እና የተደበቀ ታንክ" },
      ],
      highlights: [
        "የግራናይት ደረጃዎች፣ ትላልቅ ስላቦች እና ፓርኬ ወለል",
        "የተደበቀ የመጋረጃ ቦታ እና ባለብዙ ደረጃ ጣሪያ",
        "ብጁ ቬኒር በሮች እና ዘመናዊ የኩሽና ካቢኔቶች",
        "ጥራት ያላቸው ሳኒተሪ ዕቃዎች ገጠማ እና ሙከራ",
      ],
    },
    {
      id: "luxury",
      name: "ላግዠሪ ፍላግሺፕ / ሆቴል",
      subtitle: "ፔንትሃውሶች፣ ቡቲኮች፣ ሆቴሎች እና ዲፕሎማቲክ ቤቶች",
      rateRange: "ሙሉ ተርንኪ + ቋሚ QS",
      idealFor: "ከውጭ የመጣ ማርብል፣ CNC እንጨት እና ስማርት ቁጥጥር ለሚፈልጉ ፕሮጀክቶች።",
      specsTable: [
        { trade: "የድንጋይ ስራ", detail: "ቡክ-ማችድ ካላካታ ማርብል + ብራስ መስመሮች" },
        { trade: "የእንጨት ስራ", detail: "CNC ፍሉትድ ፓነሎች እና 2K UV ቀለም" },
        { trade: "ገጽታዎች", detail: "ቬኔሺያን ስቱኮ እና ማይክሮሲሚንት" },
        { trade: "ስማርት ቁጥጥር", detail: "DALI ስማርት መብራት እና አኮስቲክ ጣሪያ" },
      ],
      highlights: [
        "ቡክ-ማችድ የተፈጥሮ ማርብል ከብራስ መስመር ጋር",
        "ፍሉትድ የእንጨት ግድግዳ ፓነሎች እና CNC ስራዎች",
        "ማይክሮሲሚንት መታጠቢያ እና የጣሊያን ቬኔሺያን ስቱኮ",
        "DALI ስማርት መብራት እና የአኮስቲክ ጣሪያ",
      ],
    },
  ],
  testimonials: [
    {
      quote:
        "የጂፕሰም፣ የትራቨርቲን፣ የዋልነት እንጨት እና የመብራት ስራዎችን በአንድ ግልጽ BOQ በአንድ ተቋራጭ ማሰራታችን ቀደም ሲል ያጋጠመንን መዘግየት ሙሉ በሙሉ አስወግዷል።",
      author: "ኢንጂ. ተስፋዬ ኃይሌ",
      role: "የልማት ዳይሬክተር",
      project: "ቦሌ አትላስ ዋና መሥሪያ ቤት (2,450 ሜ²)",
    },
    {
      quote:
        "የማርብል ናሙናዎቻቸው እና የየደረጃው የጥራት ፍተሻ ሪፖርት እያንዳንዱን ክፍያ ከመፈጸማችን በፊት ጥራቱን እንድናረጋግጥ አስችሎናል።",
      author: "ሳራ መኮንን",
      role: "ዋና የውስጥ አርክቴክት",
      project: "ካዛንቺስ ፔንትሃውስ መኖሪያ",
    },
    {
      quote:
        "የእቃና የእጅ ዋጋ ግልጽነት እንዲሁም ፈጣን የለውጥ ግምት ፕሮጀክታችንን ከተያዘለት በጀት በ1.5% ውስጥ እንድናጠናቅቅ ረድቶናል።",
      author: "ዳዊት አበበ",
      role: "ማኔጂንግ ፓርትነር",
      project: "መስቀል ኤግዚኪዩቲቭ ላውንጅ",
    },
  ],
  faqs: [
    {
      q: "ሙሉ እቃና እጅ ዋጋ (Supply & Apply) ወይስ የእጅ ዋጋ ብቻ (Labor-Only) ትሰራላችሁ?",
      a: "ሁለቱንም አማራጮች እንሰጣለን። በሙሉ ተርንኪ ውል ሁሉንም የማጠናቀቂያ ዕቃዎች በናሙና መሠረት አቅርበን በዋስትና እንሰራለን። ዕቃውን ራስዎ ካቀረቡ ደግሞ ግልጽ በሆነ የእጅ ዋጋ BOQ እንገጥማለን።",
    },
    {
      q: "የሳይት ጥናት፣ BOQ እና የስራ ለውጦች (Variations) እንዴት ይከናወናሉ?",
      a: "በሳይት ላይ በሌዘር ልኬት ከተወሰደ በኋላ የQS ቡድናችን በክፍልና በዘርፍ የተከፋፈለ BOQ ያቀርባል። ማንኛውም የዲዛይን ለውጥ ስራ ከመጀመሩ በፊት በተስማሙበት ዋጋ ተሰልቶ ይጸድቃል።",
    },
    {
      q: "የደረጃ ክፍያ (IPC) እና የዋስትና መያዣ (Retention) እንዴት ይሰላል?",
      a: "ክፍያዎች የሚጠየቁት በትክክለኛው የስራ አፈጻጸም ደረጃ (IPC) ላይ ተመሥርቶ ነው። መደበኛ የንግድ ውሎች እስከ መጨረሻው ርክክብ ድረስ ከ5%–10% ዋስትና (Retention) ያስቀራሉ።",
    },
    {
      q: "ከርክክብ በኋላ ለስራ ጥራት ምን ዋስትና ይሰጣል?",
      a: "ሁሉም የጂፕሰም ፍሬሞች፣ የውሃ መከላከያዎች፣ የድንጋይ ንጣፍ፣ የእንጨት መገጣጠሚያዎች እና ቀለሞች ከሙሉ የፍተሻ ሰነድ ጋር የ5-ዓመት የስራ ጥራት ዋስትና አላቸው።",
    },
  ],
  cta_banner: {
    eyebrow: "የማጠናቀቂያ ስራዎን ይጀምሩ",
    title: "ከምህንድስና ቡድናችን ትክክለኛ እና ዝርዝር የBOQ ግምት ለማግኘት ዝግጁ ነዎት?",
    description:
      "የሳይት ልኬት ቀጠሮ ይያዙ ወይም ንቁ የሆኑ BOQዎችን፣ መርሃ ግብሮችን እና ክፍያዎችን ለመከታተል ወደ ፖርታል ይግቡ።",
    primary_label: "ነጻ የሳይት ጥናት ይያዙ",
    secondary_label: "የደንበኞች እና ቡድን ፖርታል",
  },
};

export function mergeWebsiteCMS(raw?: Record<string, unknown> | null, isAm = false): WebsiteCMSData {
  const base = isAm ? DEFAULT_WEBSITE_CMS_AM : DEFAULT_WEBSITE_CMS;
  if (!raw || typeof raw !== "object") return base;
  const r = raw as Partial<WebsiteCMSData>;
  const hasSavedCms = Object.keys(raw).length > 0;
  // When Amharic is active and CMS holds English/default copy, preserve custom branding name/photos cleanly while keeping Amharic defaults
  if (isAm) {
    return {
      ...base,
      branding: {
        ...base.branding,
        site_name:
          r.branding?.site_name && r.branding.site_name !== DEFAULT_WEBSITE_CMS.branding.site_name
            ? r.branding.site_name
            : base.branding.site_name,
        phone: r.branding?.phone || base.branding.phone,
        email: r.branding?.email || base.branding.email,
      },
      hero: {
        ...base.hero,
        hero_image:
          r.hero?.hero_image && r.hero.hero_image !== "/images/hero-finishing.jpg"
            ? r.hero.hero_image
            : base.hero.hero_image,
      },
      about: {
        ...base.about,
        image: r.about?.image || base.about.image,
      },
      services: base.services.map((srv, i) => ({
        ...srv,
        image: (Array.isArray(r.services) && r.services[i]?.image) || srv.image,
      })),
      portfolio: base.portfolio.map((proj, i) => ({
        ...proj,
        image: (Array.isArray(r.portfolio) && r.portfolio[i]?.image) || proj.image,
        gallery: (Array.isArray(r.portfolio) && r.portfolio[i]?.gallery) || proj.gallery,
      })),
    };
  }
  if (!hasSavedCms) return DEFAULT_WEBSITE_CMS;
  return {
    branding: { ...DEFAULT_WEBSITE_CMS.branding, ...(r.branding || {}) },
    hero: {
      ...DEFAULT_WEBSITE_CMS.hero,
      ...(r.hero || {}),
      hero_image:
        r.hero?.hero_image && r.hero.hero_image !== "/images/hero-finishing.jpg"
          ? r.hero.hero_image
          : DEFAULT_WEBSITE_CMS.hero.hero_image,
      stats: Array.isArray(r.hero?.stats) ? r.hero!.stats : DEFAULT_WEBSITE_CMS.hero.stats,
    },
    about: {
      ...DEFAULT_WEBSITE_CMS.about,
      ...(r.about || {}),
      highlights: Array.isArray(r.about?.highlights) ? r.about!.highlights : DEFAULT_WEBSITE_CMS.about.highlights,
      qa_gates: Array.isArray(r.about?.qa_gates) ? r.about!.qa_gates : DEFAULT_WEBSITE_CMS.about.qa_gates,
    },
    services: Array.isArray(r.services) ? r.services : DEFAULT_WEBSITE_CMS.services,
    portfolio: Array.isArray(r.portfolio) ? r.portfolio : DEFAULT_WEBSITE_CMS.portfolio,
    tiers: Array.isArray(r.tiers) ? r.tiers : DEFAULT_WEBSITE_CMS.tiers,
    testimonials: Array.isArray(r.testimonials) ? r.testimonials : DEFAULT_WEBSITE_CMS.testimonials,
    faqs: Array.isArray(r.faqs) ? r.faqs : DEFAULT_WEBSITE_CMS.faqs,
    cta_banner: { ...DEFAULT_WEBSITE_CMS.cta_banner, ...(r.cta_banner || {}) },
  };
}
