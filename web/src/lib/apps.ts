// The apps a brand can be opened in. Only apps that exist are listed here.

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
  {
    id: "video",
    name: "Video",
    description: "A timeline editor for reels, stories and clips, cut from the brand's videos, sound and images",
    href: (brandId) => `/video/${brandId}`,
  },
  {
    id: "ai",
    name: "Generate",
    description: "Images, video clips and voice from a prompt in the brand's look, subtitles for its videos and sound, and cutouts of its images",
    href: (brandId) => `/ai/${brandId}`,
  },
  {
    id: "loyalty",
    name: "Loyalty",
    description: "A stamp card in the brand's look, with a reward for customers who fill it",
    href: (brandId) => `/loyalty/${brandId}`,
  },
];
