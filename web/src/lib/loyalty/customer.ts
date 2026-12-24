// What customers see: a program and a card as the loyalty service shows them to
// people without an account, and the words of the pages around them. No React
// or DOM imports, so `node --test` runs it.

import type { Locale } from "./card.ts";
import type { Reward } from "./cards.ts";
import type { ProgramStyle, ProgramTexts } from "./program.ts";

export type PublicProgram = {
  slug: string;
  status: "active" | "paused";
  /** The brand's name on the card. */
  brand_name: string;
  name: string;
  reward: string;
  stamps_required: number;
  daily_limit: number | null;
  locale: Locale;
  style: ProgramStyle;
  texts: ProgramTexts;
  has_logo: boolean;
  /** The phone wallets the card can be added to. */
  wallets: Wallets;
  design_version: number;
};

export type Wallets = { google: boolean; apple: boolean };

export type CustomerCard = {
  code: string;
  first_name: string;
  stamps: number;
  /** Those of the round the card is in. The next one may ask for something else. */
  stamps_required: number;
  reward: string;
  /** Earned and not used yet, the oldest first. */
  rewards: Reward[];
  created_at: string;
  updated_at: string;
  program: PublicProgram;
};

/** How long the customer's phone remembers their card, as long as an unused card is kept. */
export const REMEMBER_SECONDS = 2 * 365 * 24 * 60 * 60;
export const CARD_COOKIE = "loyalty_card";

export const joinPath = (slug: string) => `/join/${encodeURIComponent(slug)}`;
export const cardPath = (token: string) => `/card/${encodeURIComponent(token)}`;

/** A picture of a program's cards, by its name in the loyalty service. It never changes under the same address. */
export const pictureUrl = (program: Pick<PublicProgram, "slug" | "design_version">, name: string) =>
  `${joinPath(program.slug)}/images/${program.design_version}/${name}`;

/** How many places of a card show a stamp. A card that starts over shows the full round while its reward waits. */
export const placesFilled = (card: Pick<CustomerCard, "stamps" | "stamps_required" | "rewards">) =>
  card.stamps === 0 && card.rewards.length > 0 ? card.stamps_required : card.stamps;

/** Changes whenever the card's page has something new to show. */
export const cardVersion = (card: CustomerCard) =>
  [card.updated_at, card.stamps_required, card.reward, card.rewards.length, card.program.status, card.program.design_version].join("|");

export const MAX_FIRST_NAME = 40;
/** The letters of any alphabet with their accents, the same as in the service. */
const FIRST_NAME = /^\p{L}[\p{L}\p{M} .'’-]*$/u;

const plural = (n: number, one: string, few: string, many: string) => (n === 1 ? one : n % 100 >= 1 && n % 100 <= 19 ? few : many);

const ro = {
  rule: (stamps: number, reward: string) => `La ${stamps} ${plural(stamps, "ștampilă", "ștampile", "de ștampile")} primești: ${reward}`,
  limit: (n: number) => `Cel mult ${n} ${plural(n, "ștampilă", "ștampile", "de ștampile")} pe zi`,
  firstName: "Prenumele tău",
  firstNameHint: "Îl vede cine îți scanează cardul",
  firstNameExample: "Maria",
  accept: "Accept condițiile cardului și am aflat ce date se păstrează",
  terms: "Condiții",
  privacy: "Ce date se păstrează",
  get: "Ia cardul",
  noApp: "Se deschide în browser. Nu instalezi nimic și nu îți faci cont",
  paused: "Cardul este în pauză. Deocamdată nu se dau carduri noi",
  pausedCard: "Cardul este în pauză. Nu primește ștampile, dar premiile câștigate se pot folosi",
  nameMissing: "Scrie-ți prenumele",
  nameLong: `Folosește cel mult ${MAX_FIRST_NAME} de litere`,
  nameWrong: "Folosește doar litere",
  mustAccept: "Bifează ca să iei cardul",
  tooMany: "S-au luat prea multe carduri de la această conexiune. Încearcă din nou peste o oră",
  failed: "Nu am reușit să facem cardul. Încearcă din nou",
  deleted: "Cardul a fost șters",
  show: "Arată codul la casă",
  qr: "Codul QR al cardului",
  stamps: (n: number, of: number) => `${n} din ${of} ștampile`,
  toUse: "De folosit la casă",
  // What Google's own button says. Its wallet is called this in Romania.
  google: "Adăugați la Portofel Google",
  apple: "Apple Wallet",
  walletFailed: "Portofelul nu răspunde acum. Încearcă din nou peste puțin timp",
  contact: "Contact",
  links: "Linkuri",
  remove: "Șterge cardul",
  removeTitle: "Ștergi cardul?",
  removeText: "Ștampilele și premiile se pierd. Nu se poate anula",
  cancel: "Renunță",
  removeFailed: "Nu am reușit să ștergem cardul. Încearcă din nou",
  back: "Înapoi la card",
  data: {
    title: "Ce date se păstrează",
    intro: (brand: string) => `Cardul de la ${brand} merge fără cont. Iată tot ce se păstrează despre tine`,
    kept: [
      "Prenumele pe care l-ai scris și când ai luat cardul",
      "Ștampilele, premiile și când le-ai primit sau folosit",
      "Codul cardului, care este în codul QR",
      "Adresa de internet de la care ai luat cardul, timp de o oră, ca să nu se ia prea multe carduri deodată",
    ],
    seen: "Cine le vede",
    seenText: (brand: string) => `Oamenii care lucrează la ${brand} și îți scanează cardul`,
    google: "Dacă adaugi cardul în Portofel Google, le primește și Google. Când ștergi cardul, dispar și de acolo",
    apple: "Dacă adaugi cardul în Apple Wallet, păstrăm și un cod prin care Apple îți anunță telefonul că s-a schimbat cardul. Dispare când scoți cardul din Wallet",
    long: "Cât timp",
    longText: "Prenumele se șterge imediat când ștergi cardul, iar restul după 30 de zile. Un card fără nicio ștampilă se șterge după 30 de zile, iar unul nefolosit după 2 ani",
    cookie: "Telefonul tău ține minte adresa cardului într-un cookie, ca să îl găsești când scanezi din nou afișul",
    remove: "Cum le ștergi",
    removeText: "Deschide cardul și apasă „Șterge cardul”. Poți cere asta și la casă",
    operator: "Cine răspunde de date",
    noOperator: (brand: string) => `${brand} nu a completat încă aici. Întreabă la casă`,
  },
};

const en: typeof ro = {
  rule: (stamps, reward) => `${stamps} stamps earn you: ${reward}`,
  limit: (n) => `At most ${n === 1 ? "1 stamp" : `${n} stamps`} a day`,
  firstName: "Your first name",
  firstNameHint: "Seen by whoever scans your card",
  firstNameExample: "Maria",
  accept: "I accept the terms of the card and know what is kept about me",
  terms: "Terms",
  privacy: "What is kept about you",
  get: "Get the card",
  noApp: "It opens in the browser. Nothing to install and no account",
  paused: "The card is paused. There are no new cards for now",
  pausedCard: "The card is paused. It gets no stamps, but rewards you have earned can be used",
  nameMissing: "Enter your first name",
  nameLong: `Use at most ${MAX_FIRST_NAME} letters`,
  nameWrong: "Use only letters",
  mustAccept: "Tick this to get the card",
  tooMany: "Too many cards were taken from this connection. Try again in an hour",
  failed: "We could not make the card. Try again",
  deleted: "The card was deleted",
  show: "Show the code at the counter",
  qr: "The card's QR code",
  stamps: (n, of) => `${n} of ${of} stamps`,
  toUse: "To use at the counter",
  google: "Add to Google Wallet",
  apple: "Apple Wallet",
  walletFailed: "The wallet is not answering right now. Try again in a little while",
  contact: "Contact",
  links: "Links",
  remove: "Delete the card",
  removeTitle: "Delete the card?",
  removeText: "Its stamps and rewards are lost. This cannot be undone",
  cancel: "Cancel",
  removeFailed: "We could not delete the card. Try again",
  back: "Back to the card",
  data: {
    title: "What is kept about you",
    intro: (brand) => `The card of ${brand} works without an account. This is all that is kept about you`,
    kept: [
      "The first name you entered, and when you took the card",
      "The stamps and rewards, and when you got or used them",
      "The code of the card, which is in its QR code",
      "The internet address you got the card from, for an hour, so that nobody takes too many cards at once",
    ],
    seen: "Who sees it",
    seenText: (brand) => `The people who work at ${brand} and scan your card`,
    google: "If you add the card to Google Wallet, Google gets your data too. When you delete the card, it goes from there as well",
    apple: "If you add the card to Apple Wallet, a code is kept too, with which Apple tells your phone that the card has changed. It goes when you take the card out of Wallet",
    long: "For how long",
    longText: "Your first name goes at once when you delete the card, and the rest after 30 days. A card that never got a stamp is deleted after 30 days, and one that is not used after 2 years",
    cookie: "Your phone remembers the address of the card in a cookie, so you find it when you scan the poster again",
    remove: "How to delete it",
    removeText: "Open the card and press \"Delete the card\". You can also ask at the counter",
    operator: "Who answers for the data",
    noOperator: (brand) => `${brand} has not filled this in yet. Ask at the counter`,
  },
};

export const customerWords: Record<Locale, typeof ro> = { ro, en };

/** What is wrong with a first name, or undefined. The service has the final say. */
export function firstNameProblem(name: string, locale: Locale): string | undefined {
  const words = customerWords[locale];
  const trimmed = name.trim();
  if (!trimmed) return words.nameMissing;
  if ([...trimmed].length > MAX_FIRST_NAME) return words.nameLong;
  if (!FIRST_NAME.test(trimmed)) return words.nameWrong;
}
