import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { initials } from "@/lib/initials";

/** The person's picture, or their initials when they have none or it does not load. */
export function PersonAvatar({
  name,
  url,
  size = "default",
  className,
}: {
  name: string;
  url: string;
  size?: "default" | "lg";
  className?: string;
}) {
  return (
    <Avatar size={size} className={className}>
      {url && <AvatarImage src={url} alt="" />}
      <AvatarFallback>{initials(name)}</AvatarFallback>
    </Avatar>
  );
}
