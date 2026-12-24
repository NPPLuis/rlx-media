import type { StampIcon } from "@/lib/loyalty/card";

/**
 * The brands the landing page shows its examples with. They are the project's
 * sample brands (tools/seed), with their own colors and words.
 */
export type Example = {
  id: "northwind" | "lumen" | "harbor";
  name: string;
  /** The name where there is little room. */
  short: string;
  initial: string;
  /** A serif for a roastery and a bookshop, and the page's own font for a workshop. */
  serif: boolean;
  dark: string;
  light: string;
  accent: string;
  extra: string;
  story: { title: [string, string]; lines: string[] };
  post: { title: [string, string]; line: string };
  film: string;
  card: { name: string; reward: string; stamps: number; filled: number; icon: StampIcon };
};

export const examples: Example[] = [
  {
    id: "northwind",
    name: "Northwind Coffee",
    short: "Northwind",
    initial: "N",
    serif: true,
    dark: "#5c3a21",
    light: "#f4ece1",
    accent: "#c8743a",
    extra: "#2e4a62",
    story: { title: ["Autumn", "roast"], lines: ["Washed coffees from Ethiopia", "and Colombia, roasted", "every Thursday"] },
    post: { title: ["Open", "every day"], line: "Weekdays 7 to 18, weekends 9 to 17" },
    film: "Roasting day",
    card: { name: "Coffee card", reward: "A free filter coffee", stamps: 8, filled: 5, icon: "coffee" },
  },
  {
    id: "lumen",
    name: "Lumen Cycling",
    short: "Lumen",
    initial: "L",
    serif: false,
    dark: "#29292b",
    light: "#f2f2ee",
    accent: "#e4572e",
    extra: "#6a8d4e",
    story: { title: ["Spring", "service"], lines: ["Brakes, gears, wheels", "and bearings, checked", "in one visit"] },
    post: { title: ["Same-day", "repairs"], line: "City bikes, road bikes and cargo bikes" },
    film: "One problem, one fix",
    card: { name: "Service card", reward: "A free tune-up", stamps: 6, filled: 4, icon: "star" },
  },
  {
    id: "harbor",
    name: "Harbor Books",
    short: "Harbor",
    initial: "H",
    serif: true,
    dark: "#1f2a44",
    light: "#faf7f0",
    accent: "#d9a441",
    extra: "#4f7c8a",
    story: { title: ["Reading", "night"], lines: ["A local author reads", "from a new novel.", "Thursday at 19:00"] },
    post: { title: ["New on", "the shelves"], line: "Second-hand finds in Romanian and English" },
    film: "Meet the author",
    card: { name: "Reading card", reward: "A second-hand book", stamps: 10, filled: 7, icon: "book" },
  },
];
