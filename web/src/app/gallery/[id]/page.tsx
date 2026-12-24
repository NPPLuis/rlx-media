import { Fragment, Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";

import { unpublishTemplate } from "@/app/gallery/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { CopyTemplate } from "@/components/gallery/copy-template";
import { LikeButton } from "@/components/gallery/like-button";
import { EditTemplate } from "@/components/gallery/template-forms";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { buttonVariants } from "@/components/ui/button";
import { List, ListGroup, ListItem, ListRow } from "@/components/ui/list";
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

  const count = (n: number) => n.toLocaleString("en-GB");
  const design = `/design/${template.brand.id}/${template.design_id}`;

  return (
    <article className="grid items-start gap-x-14 gap-y-10 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <title>{`${template.title}, gallery, rlx media`}</title>
      <div className="flex flex-col gap-3 lg:sticky lg:top-24">
        <TemplatePreview
          scene={previewScene(template.document, template.width, template.height)}
          width={template.width}
          height={template.height}
          className="aspect-square sm:aspect-4/3 lg:aspect-square xl:aspect-5/4"
        />
        {images > 0 && (
          <p className="px-1 text-xs text-pretty text-muted-foreground">
            {images === 1 ? "One image" : `${images} images`} from {brandName}&apos;s files{" "}
            {images === 1 ? "shows" : "show"} as a gray box. A brand&apos;s files are only open to the people who work on it
          </p>
        )}
      </div>

      <div className="flex flex-col gap-9">
        <div className="flex flex-col gap-7">
          <PageHeader title={template.title} back={{ href: galleryHref({ category: template.category }), label: categoryNames[template.category] }} />
          {template.description && <p className="-mt-3 text-pretty whitespace-pre-line text-muted-foreground">{template.description}</p>}
          <Suspense fallback={<Skeleton className="h-9 w-56 pointer-coarse:h-11" />}>
            <Actions template={template} images={images} />
          </Suspense>
        </div>

        <List>
          <ListRow title="Brand" value={template.brand.name || "Unnamed brand"} href={galleryHref({ brand: template.brand.id })} />
          <ListRow title="Published by" value={template.author.name || "A member"} href={profilePath(template.author.id)} />
          <ListRow title={template.author.name ? `More from ${template.author.name}` : "More from this member"} href={galleryHref({ author: template.author.id })} />
        </List>

        <div>
          <List>
            <ListRow title="Published" value={formatDate(template.published_at)} />
            <ListRow title="Size" value={`${template.width} × ${template.height} px`} />
            <ListRow title="Likes" value={count(template.likes_count)} />
            <ListRow title="Copies" value={count(template.copies_count)} />
          </List>
          {template.tags.length > 0 && (
            <p className="px-4 pt-3 text-xs text-muted-foreground">
              Tags:{" "}
              {template.tags.map((tag, i) => (
                <Fragment key={tag}>
                  {i > 0 && ", "}
                  <Link href={galleryHref({ tag })} className="text-link hover:underline">
                    {tag}
                  </Link>
                </Fragment>
              ))}
            </p>
          )}
        </div>

        {(template.can_edit || template.design_id) && (
          <ListGroup title="For its editors">
            <List>
              {template.design_id && <ListRow title="Open the design" href={design} />}
              {template.design_id && <ListRow title="Replace it with the design as it is now" href={`${design}/publish`} />}
              {template.can_edit && (
                <ListItem>
                  <EditTemplate
                    templateId={template.id}
                    defaults={{ title: template.title, description: template.description, category: template.category, tags: formatTags(template.tags) }}
                  />
                </ListItem>
              )}
              {template.can_edit && (
                <ListItem>
                  <ConfirmButton
                    row
                    title={`Unpublish ${template.title}`}
                    description="The template and its likes are deleted from the gallery. Copies already made stay in their brands. This cannot be undone"
                    confirm="Unpublish"
                    action={unpublishTemplate.bind(null, template.id, "gallery")}
                  >
                    Unpublish
                  </ConfirmButton>
                </ListItem>
              )}
            </List>
          </ListGroup>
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
              <Link href="/dashboard" className="text-link hover:underline">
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
    <div className="grid gap-x-14 gap-y-10 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <Skeleton aria-hidden="true" className="aspect-square w-full rounded-2xl sm:aspect-4/3 lg:aspect-square xl:aspect-5/4" />
      <div className="flex flex-col gap-9">
        <HeaderPlaceholder />
        <ListPlaceholder rows={3} />
      </div>
    </div>
  );
}
