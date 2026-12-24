import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ChevronRightIcon } from "lucide-react";

import { replaceTemplateContent, unpublishTemplate } from "@/app/gallery/actions";
import { BrandLogo } from "@/components/brands/brand-logo";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Shell } from "@/components/dashboard/shell";
import { DetailsForm, PublishForm } from "@/components/gallery/template-forms";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import { designsRequest, type Design } from "@/lib/designs/api";
import { galleryRequest, type TemplateDetail } from "@/lib/gallery/api";
import { formatTags, suggestCategory } from "@/lib/gallery/publishing";
import { categoryNames, imageCount, previewScene, templatePath } from "@/lib/gallery/templates";

export default function PublishPage({ params }: PageProps<"/design/[brandId]/[designId]/publish">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-96 w-full" />}>
        <Content params={params} />
      </Suspense>
    </Shell>
  );
}

async function Content({ params }: Pick<PageProps<"/design/[brandId]/[designId]/publish">, "params">) {
  const { brandId, designId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The design could not be loaded");
  }
  const design = result.data;
  if (design.brand_id !== brand.id) notFound();

  // The template published from this design, if there is one, with its document.
  const found = await galleryRequest<{ id: string }>(`/designs/${design.id}/template`, { token });
  if (!found.ok && found.error.code !== "template_not_found") throw new Error("The gallery could not be reached");
  let template: TemplateDetail | null = null;
  if (found.ok) {
    const read = await galleryRequest<TemplateDetail>(`/templates/${found.data.id}`, { token });
    if (!read.ok && read.status !== 404) throw new Error("The gallery could not be reached");
    if (read.ok) template = read.data;
  }

  const shown = template ?? { document: design.document, width: design.width, height: design.height };
  const images = imageCount(shown.document);
  const scene = previewScene(shown.document, shown.width, shown.height);
  const brandFonts = scene.nodes.some((node) => node.type === "text" && node.brandFont !== undefined);
  const editor = `/design/${brand.id}/${design.id}`;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Publish ${design.name}, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <nav aria-label="Breadcrumb" className="flex min-w-0 flex-wrap items-center gap-2 text-sm">
          <Link href={`/dashboard/brands/${brand.id}`} className="flex min-w-0 items-center gap-2 text-muted-foreground transition-colors hover:text-foreground">
            <BrandLogo brand={brand} size="xs" />
            <span className="truncate">{brand.name}</span>
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={`/design/${brand.id}`} className="text-muted-foreground transition-colors hover:text-foreground">
            Design
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={editor} className="min-w-0 truncate text-muted-foreground transition-colors hover:text-foreground">
            {design.name}
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <span className="font-medium">Gallery</span>
        </nav>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">{template ? "In the gallery" : "Publish to the gallery"}</h1>
          <p className="mt-1 text-sm text-pretty text-muted-foreground">
            {template
              ? `${design.name} is a template that anyone can find in the gallery, also without an account`
              : `Share ${design.name} as a template. Anyone can find it in the gallery, and members can copy it into their brands`}
          </p>
        </div>
      </header>

      <div className="grid gap-10 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div className="flex flex-col gap-3">
          <TemplatePreview scene={scene} width={shown.width} height={shown.height} />
          <p className="text-xs text-muted-foreground">
            {template ? "The template as the gallery shows it" : "The design as it is saved now, as the gallery will show it"}
            {images > 0 &&
              `. ${images === 1 ? "Its image" : `Its ${images} images`} from ${brand.name}'s files ${images === 1 ? "shows" : "show"} as a gray box, since the files are open only to the brand's people`}
            {brandFonts && ". Texts in a brand font show in their fallback font, since the font files are open only to the brand's people"}
          </p>
        </div>

        <div className="flex flex-col gap-8">
          {!allowed.edit ? (
            <p className="text-sm text-muted-foreground">
              Only the owner and the editors of {brand.name} publish its designs.
              {template && (
                <>
                  {" "}
                  <Link href={templatePath(template.id)} className="text-foreground hover:underline">
                    View the template
                  </Link>
                </>
              )}
            </p>
          ) : !template ? (
            <PublishForm
              brandId={brand.id}
              designId={design.id}
              defaults={{ title: design.name.slice(0, 100), description: "", category: suggestCategory(design.width, design.height), tags: "" }}
            />
          ) : (
            <Published template={template} designId={design.id} />
          )}
        </div>
      </div>
    </div>
  );
}

function Section({ title, description, children }: { title: string; description?: ReactNode; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4">
      <div>
        <h2 className="font-medium">{title}</h2>
        {description && <p className="mt-1 text-sm text-pretty text-muted-foreground">{description}</p>}
      </div>
      {children}
    </section>
  );
}

function Published({ template, designId }: { template: TemplateDetail; designId: string }) {
  return (
    <>
      <div className="flex flex-col gap-4">
        <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-2 text-sm">
          <dt className="text-muted-foreground">Title</dt>
          <dd className="truncate">{template.title}</dd>
          <dt className="text-muted-foreground">Category</dt>
          <dd>{categoryNames[template.category]}</dd>
          <dt className="text-muted-foreground">Published</dt>
          <dd className="tabular-nums">{formatDate(template.published_at)}</dd>
          <dt className="text-muted-foreground">Likes and copies</dt>
          <dd className="tabular-nums">
            {template.likes_count.toLocaleString("en-GB")} {template.likes_count === 1 ? "like" : "likes"},{" "}
            {template.copies_count.toLocaleString("en-GB")} {template.copies_count === 1 ? "copy" : "copies"}
          </dd>
        </dl>
        <Link href={templatePath(template.id)} className={buttonVariants({ variant: "outline", className: "self-start" })}>
          View in the gallery
        </Link>
      </div>

      <Separator />
      <Section title="Details" description="What people see and search for in the gallery">
        <DetailsForm
          templateId={template.id}
          version={template.updated_at}
          defaults={{ title: template.title, description: template.description, category: template.category, tags: formatTags(template.tags) }}
        />
      </Section>

      <Separator />
      <Section
        title="Content"
        description="The template keeps the design as it was when it was published or last replaced. Later changes to the design stay out of the gallery until you replace the content"
      >
        <div>
          <ConfirmButton
            variant="outline"
            title="Replace the content"
            description="The template takes the design's size and content as they are saved now. Likes and copies stay"
            confirm="Replace content"
            action={replaceTemplateContent.bind(null, designId)}
          >
            Replace with the current design
          </ConfirmButton>
        </div>
      </Section>

      <Separator />
      <Section title="Unpublish" description="Takes the template out of the gallery with its likes. Copies already made stay in their brands">
        <div>
          <ConfirmButton
            title={`Unpublish ${template.title}`}
            description="The template and its likes are deleted from the gallery. The design itself stays. This cannot be undone"
            confirm="Unpublish"
            action={unpublishTemplate.bind(null, template.id, "design")}
          >
            Unpublish
          </ConfirmButton>
        </div>
      </Section>
    </>
  );
}
