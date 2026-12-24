import {
  BrandsIcon,
  FileTextIcon,
  FilmIcon,
  FolderIcon,
  GalleryIcon,
  OverviewIcon,
  PenToolIcon,
  SettingsIcon,
  SparklesIcon,
  StampIcon,
  UserIcon,
  UsersIcon,
  type Icon,
} from "@/components/icons";

/** The icon of every section and app, by its id. */
export const placeIcons: Record<string, Icon> = {
  overview: OverviewIcon,
  description: FileTextIcon,
  files: FolderIcon,
  people: UsersIcon,
  settings: SettingsIcon,
  design: PenToolIcon,
  video: FilmIcon,
  ai: SparklesIcon,
  loyalty: StampIcon,
  brands: BrandsIcon,
  gallery: GalleryIcon,
  account: UserIcon,
};
