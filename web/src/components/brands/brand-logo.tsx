import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { cn } from "@/lib/utils";
import { initials } from "@/lib/initials";

const sizes = {
  xs: { box: "size-5", radius: "rounded-md after:rounded-md", inner: "rounded-md", text: "text-[10px]" },
  lg: { box: "size-24", radius: "rounded-xl after:rounded-xl", inner: "rounded-xl", text: "text-2xl" },
  xl: { box: "size-28", radius: "rounded-2xl after:rounded-2xl", inner: "rounded-2xl", text: "text-3xl" },
};

type BrandLogoProps = {
  brand: { id: string; name: string; has_logo: boolean; updated_at: string };
  size: keyof typeof sizes;
  className?: string;
};

/** The brand's logo, or its initials when it has none. The image comes through the web server. */
export function BrandLogo({ brand, size, className }: BrandLogoProps) {
  const s = sizes[size];
  return (
    <Avatar className={cn(s.box, s.radius, className)}>
      {brand.has_logo && (
        <AvatarImage
          src={`/dashboard/brands/${brand.id}/logo?v=${encodeURIComponent(brand.updated_at)}`}
          alt={`${brand.name} logo`}
          className={cn(s.inner, "object-contain")}
        />
      )}
      <AvatarFallback className={cn(s.inner, s.text)}>{initials(brand.name)}</AvatarFallback>
    </Avatar>
  );
}
