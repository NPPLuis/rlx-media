// The apps a brand can be opened in. Only apps that exist are listed here;
// planned ones are named as plain text on the overview.

export type BrandApp = {
  id: string;
  name: string;
  description: string;
  href: (brandId: string) => string;
};

export const apps: BrandApp[] = [
  {
    id: "design",
    name: "Design",
    description: "A vector editor for posts, stories, slides and print, with the brand's colors and images",
    href: (brandId) => `/design/${brandId}`,
  },
];

export const plannedApps = "a video editor and generative AI that works from the brand";
