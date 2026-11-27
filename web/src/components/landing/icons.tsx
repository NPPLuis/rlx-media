import type { SVGProps } from "react";

function Icon({ children, ...props }: SVGProps<SVGSVGElement>) {
  return (
    <svg
      viewBox="0 0 24 24"
      width="24"
      height="24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      {children}
    </svg>
  );
}

type Props = SVGProps<SVGSVGElement>;

export const VideoIcon = (p: Props) => (
  <Icon {...p}>
    <rect x="3" y="4" width="18" height="12" rx="2" />
    <path d="m10 8 4 2-4 2z" />
    <path d="M3 20h18M7 18.5v3M13 18.5v3" />
  </Icon>
);

export const IllustrationIcon = (p: Props) => (
  <Icon {...p}>
    <circle cx="8" cy="8" r="4.5" />
    <rect x="10.5" y="10.5" width="10" height="10" rx="1.5" />
  </Icon>
);

export const SparkIcon = (p: Props) => (
  <Icon {...p}>
    <path d="M11 3.5 12.8 9l5.7 2-5.7 2L11 18.5 9.2 13 3.5 11l5.7-2z" />
    <path d="M18.5 3v4M16.5 5h4M19 17v3M17.5 18.5h3" />
  </Icon>
);

export const PlugIcon = (p: Props) => (
  <Icon {...p}>
    <path d="M9 3v5M15 3v5" />
    <path d="M6 8h12v3a6 6 0 0 1-12 0z" />
    <path d="M12 17v4" />
  </Icon>
);

export const SwatchIcon = (p: Props) => (
  <Icon {...p}>
    <path d="M12 3a9 9 0 1 0 0 18c1.4 0 2-1 2-2 0-1.6-1-2 0-3.2.8-1 2.2-.8 3.5-.8A3.5 3.5 0 0 0 21 11.5 8.8 8.8 0 0 0 12 3z" />
    <circle cx="7.5" cy="11.5" r="1" />
    <circle cx="10.5" cy="7.5" r="1" />
    <circle cx="15" cy="7.5" r="1" />
  </Icon>
);

export const FolderIcon = (p: Props) => (
  <Icon {...p}>
    <path d="M3 7a2 2 0 0 1 2-2h4l2 2.5h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
    <path d="M7.5 14h5" />
  </Icon>
);

export const TemplateIcon = (p: Props) => (
  <Icon {...p}>
    <rect x="3" y="3" width="18" height="18" rx="2.5" />
    <path d="M3 9h18M9 9v12" />
  </Icon>
);

export const ToolsIcon = (p: Props) => (
  <Icon {...p}>
    <path d="M6 2v16h16" />
    <path d="M2 6h16v16" />
  </Icon>
);

export const CheckIcon = (p: Props) => (
  <Icon {...p}>
    <path d="m5 12.5 4.5 4.5L19 7.5" />
  </Icon>
);
