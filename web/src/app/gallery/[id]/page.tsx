import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CopyIcon, HeartIcon } from "lucide-react";

import { unpublishTemplate } from "@/app/gallery/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { CopyTemplate } from "@/components/gallery/copy-template";
import { LikeButton } from "@/components/gallery/like-button";
import { EditTemplate } from "@/components/gallery/template-forms";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { profilePath } from "@/lib/auth/profiles";
import { optionalAccount } from "@/lib/auth/session";
import { brandsRequest, formatDate, type BrandSummary } from "@/lib/brands/api";
import { galleryRead, type TemplateDetail } from "@/lib/gallery/api";
import { formatTags } from "@/lib/gallery/publishing";
import { categoryNames, galleryHref, imageCount, isTemplateId, previewScene } from "@/lib/gallery/templates";
import type { Page } from "@/lib/http";

export default function TemplatePage({ params }: PageProps<"/gallery/[id]">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/gallery/[id]">, "params">) {
  const { id } = await params;
  if (!isTemplateId(id)) notFound();
  const session = await optionalAccount();
  const result = await galleryRead<TemplateDetail>(`/templates/${id}`, session?.token);
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The template could not be loaded");
  }
  const template = result.data;
  const images = imageCount(template.document);
  const brandName = template.brand.name || "its brand";

  return (
    <article className="grid gap-10 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <title>{`${template.title}, gallery, rlx media`}</title>
      <div className="flex flex-col gap-3">
        <TemplatePreview
          scene={previewScene(template.document, template.width, template.height)}
          width={template.width}
          height={template.height}
          inset="inset-6 sm:inset-10"
        />
        {images > 0 && (
          <p className="text-xs text-muted-foreground">
            {images === 1 ? "One image" : `${images} images`} from {brandName}&apos;s files{" "}
            {images === 1 ? "shows" : "show"} as a gray box. A brand&apos;s files are only open to the people who work on it
          </p>
        )}
      </div>

      <div className="flex flex-col gap-8">
        <header className="flex flex-col gap-2">
          <p className="text-sm text-muted-foreground">
            <Link href={galleryHref({ category: template.category })} className="transition-colors hover:text-foreground">
              {categoryNames[template.category]}
            </Link>
          </p>
          <h1 className="text-2xl font-semibold tracking-tight text-balance">{template.title}</h1>
          {template.description && <p className="text-pretty whitespace-pre-line text-muted-foreground">{template.description}</p>}
        </header>

        <Suspense fallback={<Skeleton className="h-9 w-56" />}>
          <Actions template={template} images={images} />
        </Suspense>

        {template.can_edit && (
          <div className="flex flex-wrap items-start gap-2">
            <EditTemplate
              templateId={template.id}
              defaults={{ title: template.title, description: template.description, category: template.category, tags: formatTags(template.tags) }}
            />
            <ConfirmButton
              variant="outline"
              title={`Unpublish ${template.title}`}
              description="The template and its likes are deleted from the gallery. Copies already made stay in their brands. This cannot be undone"
              confirm="Unpublish"
              action={unpublishTemplate.bind(null, template.id, "gallery")}
            >
              Unpublish
            </ConfirmButton>
          </div>
        )}

        <Separator />

        <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-3 text-sm">
          <dt className="text-muted-foreground">Brand</dt>
          <dd className="truncate">
            <Link href={galleryHref({ brand: template.brand.id })} className="hover:underline">
              {template.brand.name || "Unnamed brand"}
            </Link>
          </dd>
          <dt className="text-muted-foreground">Published by</dt>
          <dd className="truncate">
            <Link href={profilePath(template.author.id)} className="hover:underline">
              {template.author.name || "A member"}
            </Link>
            <span className="text-muted-foreground">, </span>
            <Link href={galleryHref({ author: template.author.id })} className="text-muted-foreground hover:text-foreground hover:underline">
              more templates
            </Link>
          </dd>
          <dt className="text-muted-foreground">Published</dt>
          <dd className="tabular-nums">{formatDate(template.published_at)}</dd>
          <dt className="text-muted-foreground">Size</dt>
          <dd className="tabular-nums">
            {template.width} × {template.height} px
          </dd>
          <dt className="text-muted-foreground">Likes</dt>
          <dd className="flex items-center gap-1.5 tabular-nums">
            <HeartIcon aria-hidden="true" className="size-4 text-muted-foreground" />
            {template.likes_count.toLocaleString("en-GB")}
          </dd>
          <dt className="text-muted-foreground">Copies</dt>
          <dd className="flex items-center gap-1.5 tabular-nums">
            <CopyIcon aria-hidden="true" className="size-4 text-muted-foreground" />
            {template.copies_count.toLocaleString("en-GB")}
          </dd>
          {template.tags.length > 0 && (
            <>
              <dt className="text-muted-foreground">Tags</dt>
              <dd>
                <ul className="flex flex-wrap gap-x-3 gap-y-1">
                  {template.tags.map((tag) => (
                    <li key={tag}>
                      <Link href={galleryHref({ tag })} className="text-muted-foreground hover:text-foreground hover:underline">
                        {tag}
                      </Link>
                    </li>
                  ))}
                </ul>
              </dd>
            </>
          )}
        </dl>

        {template.design_id && (
          <>
            <Separator />
            <p className="text-sm text-muted-foreground">
              Published from a design of {brandName}.{" "}
              <Link href={`/design/${template.brand.id}/${template.design_id}`} className="text-foreground hover:underline">
                Open the design
              </Link>{" "}
              or{" "}
              <Link href={`/design/${template.brand.id}/${template.design_id}/publish`} className="text-foreground hover:underline">
                replace the template with its current state
              </Link>
            </p>
          </>
        )}
      </div>
    </article>
  );
}

/** Like and copy for members, a way to sign in for visitors. */
async function Actions({ template, images }: { template: TemplateDetail; images: number }) {
  const session = await optionalAccount();
  if (!session) {
    return (
      <div className="flex flex-col gap-2">
        <Link href="/login" className={buttonVariants({ className: "self-start" })}>
          Sign in to copy
        </Link>
        <p className="text-xs text-muted-foreground">Members copy templates into their brands and like them</p>
      </div>
    );
  }

  const result = await brandsRequest<Page<BrandSummary>>("/brands?sort=name&per_page=100", { token: session.token });
  const brands = result.ok
    ? result.data.data.filter((b) => b.role !== "viewer").map((b) => ({ value: b.id, label: b.name }))
    : [];

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-start gap-2">
        {brands.length > 0 && (
          <CopyTemplate
            templateId={template.id}
            title={template.title}
            brands={brands}
            sourceBrandId={template.brand.id}
            images={images}
          />
        )}
        <LikeButton templateId={template.id} liked={template.liked} />
      </div>
      {brands.length === 0 && (
        <p className="text-xs text-muted-foreground">
          {result.ok ? (
            <>
              To copy a template, you need a brand you own or edit.{" "}
              <Link href="/dashboard" className="text-foreground hover:underline">
                Go to your brands
              </Link>
            </>
          ) : (
            "Your brands could not be loaded, so copying is not available right now"
          )}
        </p>
      )}
    </div>
  );
}

function Placeholder() {
  return (
    <div className="grid gap-10 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]" aria-hidden="true">
      <Skeleton className="aspect-square w-full rounded-xl" />
      <div className="flex flex-col gap-4">
        <Skeleton className="h-4 w-20" />
        <Skeleton className="h-8 w-64" />
        <Skeleton className="h-16 w-full" />
        <Skeleton className="h-9 w-56" />
      </div>
    </div>
  );
}
