"use client";

import { useCallback, useEffect, useMemo, useRef, useState, useTransition, type ReactNode } from "react";
import { flushSync } from "react-dom";
import Link from "next/link";
import { AlignCenterIcon, AlignLeftIcon, AlignRightIcon, ChevronLeftIcon, PlusIcon, XIcon } from "@/components/icons";

import type { SaveResult } from "@/app/loyalty/actions";
import { TextField } from "@/components/forms/text-field";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel, FieldTitle } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import type { BrandColor } from "@/lib/brands/api";
import type { BrandFont } from "@/lib/brands/fonts";
import { UNREACHABLE, type FormState } from "@/lib/forms";
import {
  MAX_DAILY,
  MAX_LINKS,
  MAX_STAMPS,
  MIN_SIZE,
  MIN_STAMPS,
  checkCard,
  googleLimits,
  icons,
  inLocale,
  limits,
  newCard,
  pictureKinds,
  type Card,
  type CardColors,
  type CardStyle,
  type CardTexts,
  type Locale,
  type PictureKind,
} from "@/lib/loyalty/card";
import { STAMP_CONTRAST, TEXT_CONTRAST, checkContrast } from "@/lib/loyalty/contrast";
import { behindLogo, looks } from "@/lib/loyalty/looks";
import { cn } from "@/lib/utils";

import { BlobImage } from "./blob-image";
import { AppleCard, GoogleCard, WebPreview } from "./card-previews";
import { DesignPicker, DesignPicture } from "./design-picker";
import { Choice, ColorField, PictureField, Slider } from "./fields";
import { bandColors, readPicture, type Picture, type Pictures } from "./pictures";
import { stampIcons } from "./stamp-icon";
import { useBand } from "./use-band";
import { useFit } from "./use-fit";

export type CardEditorProps = {
  /** Of the page, in the bar above the card. */
  title: string;
  brand: { id: string; name: string; has_logo: boolean; updated_at: string; colors: BrandColor[]; fonts: BrandFont[] };
  /** The saved card, or null for the brand's first. */
  saved: Card | null;
  /** The version of the saved card, 0 for none. */
  version: number;
  /** Where the saved card's pictures load from. */
  savedPictures: Record<PictureKind, string | null>;
  /** The design behind the stamps as it is now, or null when there is none or it was deleted. */
  design: { id: string; name: string; version: number } | null;
  /** How many customers have the card, and how many of them are part of the way through a round. */
  customers: { cards: number; inRound: number };
  /** Saves the card with the pictures that changed since the given version, each under its kind: a PNG, or empty text for one taken away. */
  save: (version: number, card: Card, pictures: FormData) => Promise<SaveResult>;
};

const none: Pictures = { logo: null, stamp: null, empty: null, background: null };

const views = {
  web: { label: "Web", card: WebPreview, note: "The page customers open without an app. All of it follows your choices" },
  google: { label: "Google", card: GoogleCard, note: "Google Wallet picks the font, the text color and where things go" },
  apple: { label: "Apple", card: AppleCard, note: "Apple Wallet picks the font and where things go. An Apple Watch leaves the stamps out" },
};
type View = keyof typeof views;

const parts = { look: "Look", stamps: "Stamps", reward: "Reward", texts: "Texts" };
type Part = keyof typeof parts;

/** Where a field is, by the name a problem with it has. */
const partOf = (field: string): Part =>
  field === "stamp" || field === "empty"
    ? "stamps"
    : field === "reward" || field === "stampsRequired" || field === "dailyLimit"
      ? "reward"
      : field === "background" || field.startsWith("colors.")
        ? "look"
        : "texts";

const panel = "min-h-0 overflow-y-auto overscroll-contain px-5 [scrollbar-gutter:stable] [scrollbar-width:thin]";

const stampCounts = Array.from({ length: MAX_STAMPS - MIN_STAMPS + 1 }, (_, i) => String(MIN_STAMPS + i));
const dailyLimits = [{ value: "none", label: "No limit" }, ...Array.from({ length: MAX_DAILY }, (_, i) => ({ value: String(i + 1), label: String(i + 1) }))];
const languages: { value: Locale; label: string }[] = [
  { value: "ro", label: "Romanian" },
  { value: "en", label: "English" },
];

const noColors: string[] = [];
const sameColors = (a: CardColors, b: CardColors) => Object.entries(a).every(([name, color]) => b[name as keyof CardColors] === color);

const load = async (url: string) => {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`The picture answered ${response.status}`);
  return response.blob();
};

/** The look, the rules and the texts of a loyalty card, next to the card as customers get it. Changes stay here until Save. */
export function CardEditor({ title, brand, saved, version, savedPictures, design, customers, save }: CardEditorProps) {
  const [draft, setCard] = useState<Card>(() => saved ?? newCard(brand));
  const [pictures, setPictures] = useState<Pictures>(none);
  // The color behind the logo follows the logo and the colors, once the logo is here.
  const { logo } = pictures;
  const logoBackground = !logo
    ? draft.style.logoBackground
    : logo.cutout.length > 0
      ? behindLogo(logo.cutout, draft.style.colors)
      : draft.style.colors.background;
  const card = useMemo<Card>(() => ({ ...draft, style: { ...draft.style, logoBackground } }), [draft, logoBackground]);
  // What the service has.
  const [kept, setKept] = useState({ version, card: saved, pictures: none });

  const set = (patch: Partial<Card>) => setCard((c) => ({ ...c, ...patch }));
  const setStyle = (patch: Partial<CardStyle>) => setCard((c) => ({ ...c, style: { ...c.style, ...patch } }));
  const setTexts = (patch: Partial<CardTexts>) => setCard((c) => ({ ...c, texts: { ...c.texts, ...patch } }));
  const setColor = (name: keyof CardColors, color: string) => setCard((c) => ({ ...c, style: { ...c.style, colors: { ...c.style.colors, [name]: color } } }));

  const { style, texts } = card;
  const { colors } = style;
  const brandName = card.displayName.trim() || brand.name;

  // Pictures ------------------------------------------------------------------------

  const put = useCallback((kind: PictureKind, picture: Picture | null) => setPictures((current) => ({ ...current, [kind]: picture })), []);

  const [loadFailed, setLoadFailed] = useState(false);
  const takeBrandLogo = useCallback(
    () =>
      load(`/dashboard/brands/${brand.id}/logo?v=${encodeURIComponent(brand.updated_at)}`)
        .then((file) => readPicture(file, "logo"))
        .then(
          (logo) => {
            put("logo", logo);
            // Colors nobody has touched yet make room for the logo on the stamps.
            setCard((c) =>
              sameColors(c.style.colors, looks(brand.colors)[0].colors)
                ? { ...c, style: { ...c.style, colors: looks(brand.colors, logo.cutout)[0].colors } }
                : c,
            );
          },
          // Without a logo the browser can draw, the card shows the brand's initials and stamps an icon.
          () => setCard((c) => (c.style.stamp === "logo" ? { ...c, style: { ...c.style, stamp: "icon" } } : c)),
        ),
    [brand.id, brand.updated_at, brand.colors, put],
  );

  // Once, on open: the saved pictures, or the brand's logo for a new card.
  const opened = useRef(false);
  useEffect(() => {
    if (opened.current) return;
    opened.current = true;
    if (!saved && brand.has_logo) void takeBrandLogo();
    for (const kind of pictureKinds) {
      const url = savedPictures[kind];
      if (url) {
        load(url)
          .then((file) => readPicture(file, kind))
          .then(
            (picture) => {
              put(kind, picture);
              setKept((k) => ({ ...k, pictures: { ...k.pictures, [kind]: picture } }));
            },
            () => setLoadFailed(true),
          );
      }
    }
  }, [brand.has_logo, put, saved, savedPictures, takeBrandLogo]);

  // The design behind the stamps ------------------------------------------------------

  const [choosing, setChoosing] = useState(false);
  const [source, setSource] = useState(design);
  // The design being made into a picture.
  const [drawing, setDrawing] = useState<{ id: string; name: string } | null>(null);
  const [drawFailed, setDrawFailed] = useState(false);
  const draw = (chosen: { id: string; name: string }) => {
    setDrawFailed(false);
    setDrawing(chosen);
  };
  const outdated = source !== null && card.design?.id === source.id && card.design.version !== source.version;

  // Contrast ------------------------------------------------------------------------

  const picture = style.background === "color" ? null : pictures.background;
  const [seen, setSeen] = useState<{ picture: Picture; colors: string[] } | null>(null);
  useEffect(() => {
    if (!picture) return;
    let live = true;
    bandColors(picture.png, colors.background, colors.overlay, style.overlayOpacity).then(
      (found) => live && setSeen({ picture, colors: found }),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [picture, colors.background, colors.overlay, style.overlayOpacity]);
  const behindStamps = picture && seen?.picture === picture ? seen.colors : colors.background;
  // What is drawn on the stamp color. The service picks a color for an icon that shows on it.
  const stamped = style.stamp === "logo" ? pictures.logo : style.stamp === "picture" ? pictures.stamp : null;
  const onStamp = stamped?.cutout ?? noColors;
  const stampCheck = useMemo(() => checkContrast(colors.stamp, STAMP_CONTRAST, behindStamps, onStamp), [colors.stamp, behindStamps, onStamp]);
  // A picture without a shape is stamped as it is, so the stamp color does not show.
  const stampColorShows = style.shape !== "none" || style.stamp === "icon";

  // Preview -------------------------------------------------------------------------

  const [view, setView] = useState<View>("web");
  const [part, setPart] = useState<Part>("look");
  const [stamps, setStamps] = useState(5);
  const shown = Math.min(stamps, card.stampsRequired);
  const band = useBand(brand.id, card, pictures, kept.pictures, shown, view === "google" ? "google" : "apple");
  const Preview = views[view].card;

  // Saving --------------------------------------------------------------------------

  const [tried, setTried] = useState(false);
  const [refused, setRefused] = useState<FormState>({});
  const [confirming, setConfirming] = useState(false);
  const [pending, start] = useTransition();

  const found = checkCard(card, { logo: !!pictures.logo, stamp: !!pictures.stamp, empty: !!pictures.empty, background: !!pictures.background });
  // Problems show after the first try, and each goes away once it is fixed. What the service refused stays until the next try.
  const problems: Record<string, string> = { ...(tried && found), ...refused.fields };
  const changed = pictureKinds.filter((kind) => pictures[kind] !== kept.pictures[kind]);
  const dirty = JSON.stringify(card) !== JSON.stringify(kept.card) || changed.length > 0;
  const roundChanged = kept.card !== null && (kept.card.stampsRequired !== card.stampsRequired || kept.card.reward !== card.reward);

  const send = () =>
    start(async () => {
      const form = new FormData();
      for (const kind of changed) {
        const picture = pictures[kind];
        if (picture) form.set(kind, picture.png, `${kind}.png`);
        else form.set(kind, "");
      }
      // Without a connection the action throws, and nobody should lose their work to that.
      const result = await save(kept.version, card, form).catch(() => null);
      setConfirming(false);
      setRefused(!result ? { message: UNREACHABLE } : result.done ? {} : { message: result.message, fields: result.fields });
      if (!result) return;
      // Only a part may have been saved. And what was changed while this save was on its way is still to be saved.
      setKept((k) => ({
        version: result.version,
        card: result.card ? card : k.card,
        pictures: { ...k.pictures, ...Object.fromEntries(result.pictures.map((kind) => [kind, pictures[kind]])) },
      }));
      if (result.done) setTried(false);
    });

  const submit = () => {
    setTried(true);
    setRefused({});
    const first = Object.keys(found)[0];
    if (first) {
      // The field is only on the page once its part is.
      flushSync(() => setPart(partOf(first)));
      document.getElementById(`card-${first}`)?.focus();
    } else if (customers.cards > 0) setConfirming(true);
    else send();
  };

  useEffect(() => {
    if (!dirty) return;
    const onBeforeUnload = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [dirty]);

  const offered = looks(brand.colors, style.shape === "none" ? [] : onStamp);
  const status = pending
    ? "Saving"
    : loadFailed
      ? "Some of the card's pictures could not be loaded. Reload the page before you save"
      : (refused.message ??
        (Object.keys(problems).length > 0 ? "Check the fields marked in red" : dirty ? (kept.card ? "Unsaved changes" : "Not saved yet") : "Saved"));

  const { room, object, scale } = useFit(1.35);

  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        submit();
      }}
      className="flex flex-col lg:h-[calc(100dvh-1.5rem)]"
    >
      <header className="bar sticky top-0 z-30 -mx-5 flex h-16 shrink-0 items-center gap-3 px-3 lg:static lg:mx-0 lg:pr-1">
        <Link href={`/loyalty/${brand.id}`} className={buttonVariants({ variant: "ghost", size: "icon" })} aria-label="Back to the loyalty card">
          <ChevronLeftIcon />
        </Link>
        <div className="min-w-0 flex-1">
          <h1 className="truncate text-base font-semibold">{title}</h1>
          <p
            aria-live="polite"
            className={cn(
              "text-xs text-pretty text-muted-foreground",
              (refused.message || loadFailed || Object.keys(problems).length > 0) && "text-destructive",
            )}
          >
            {status}
          </p>
        </div>
        {kept.card && !dirty ? (
          <Link href={`/loyalty/${brand.id}`} className={buttonVariants({ variant: "outline" })}>
            Done
          </Link>
        ) : (
          <Button type="submit" disabled={pending || !dirty || loadFailed} aria-busy={pending}>
            Save card
          </Button>
        )}
      </header>

      <div className="flex min-h-0 flex-col gap-3 lg:grid lg:flex-1 lg:grid-cols-[minmax(0,1fr)_380px]">
        {/* The card on its own ground. On a phone it stays in sight while the settings pass under it. */}
        <section
          aria-label="Preview"
          className="sticky top-16 z-20 -mx-5 grid grid-cols-[156px_minmax(0,1fr)] items-center gap-4 bg-background px-5 pb-3 lg:static lg:mx-0 lg:flex lg:flex-col lg:gap-0 lg:p-0 max-lg:[@media(max-height:600px)]:static"
        >
          <div ref={room} className="relative h-62 w-full min-w-0 lg:order-2 lg:h-auto lg:min-h-0 lg:flex-1" inert>
            <div
              ref={object}
              className={cn("absolute top-1/2 left-1/2 drop-shadow-object transition-opacity", scale === null && "opacity-0")}
              style={{ transform: `translate(-50%, -50%) scale(${scale ?? 1})` }}
            >
              <Preview
                card={card}
                name={brandName}
                logo={pictures.logo}
                stamps={shown}
                band={
                  <div
                    className={cn("w-full transition-opacity", band.image && !band.current && "opacity-60")}
                    style={{ aspectRatio: view === "google" ? "1032 / 812" : "1125 / 432", backgroundColor: colors.background }}
                  >
                    {band.image && <BlobImage blob={band.image} className="size-full object-cover" />}
                  </div>
                }
              />
            </div>
          </div>
          <div className="flex min-w-0 flex-col gap-4 lg:contents">
            <Tabs value={view} onValueChange={(v) => setView(v as View)} className="lg:order-1 lg:w-72 lg:pb-6">
              <TabsList aria-label="Where the card is shown" className="w-full">
                {Object.entries(views).map(([value, { label }]) => (
                  <TabsTrigger key={value} value={value} className="px-1.5 text-xs">
                    {label}
                  </TabsTrigger>
                ))}
              </TabsList>
            </Tabs>
            <div className="flex flex-col gap-1 lg:order-3 lg:w-80 lg:pt-6 lg:pb-2">
              <Slider label="Stamps" value={shown} min={0} max={card.stampsRequired} shown={`${shown} of ${card.stampsRequired}`} onChange={setStamps} />
              <p className="text-xs text-pretty text-muted-foreground lg:min-h-9 lg:text-center" role={band.failed ? "alert" : undefined}>
                {band.failed ? "The stamps could not be drawn. Change something to try again" : views[view].note}
              </p>
            </div>
          </div>
        </section>

        <Tabs value={part} onValueChange={(next) => setPart(next as Part)} className="surface min-h-0 gap-0 overflow-clip lg:mb-0">
          <div className="p-4 pb-2">
            <TabsList aria-label="Settings of the card" className="w-full">
              {Object.entries(parts).map(([value, label]) => (
                <TabsTrigger key={value} value={value} className="px-1.5 text-xs">
                  {label}
                  {Object.keys(problems).some((field) => partOf(field) === value) && (
                    <span className="size-1.5 rounded-full bg-destructive">
                      <span className="sr-only">, has a problem</span>
                    </span>
                  )}
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
          <TabsContent value="look" className={panel}>
            <Group title="Color sets" note="Made of the brand's own colors. Change any of them below">
              <div className="grid grid-cols-4 gap-2.5">
                {offered.map((look) => {
                  const active = sameColors(look.colors, colors);
                  return (
                    <button
                      key={look.id}
                      type="button"
                      aria-pressed={active}
                      onClick={() => setStyle({ colors: look.colors })}
                      className="flex min-w-0 flex-col gap-1.5 rounded-lg text-left"
                    >
                      <span
                        aria-hidden="true"
                        className={cn(
                          "flex h-12 w-full items-center justify-center gap-1 rounded-lg inset-ring inset-ring-border",
                          active && "ring-2 ring-primary ring-offset-2 ring-offset-card",
                        )}
                        style={{ backgroundColor: look.colors.background }}
                      >
                        <span className="size-3.5 rounded-full" style={{ backgroundColor: look.colors.stamp }} />
                        <span className="size-3.5 rounded-full" style={{ backgroundColor: look.colors.stamp }} />
                        <span className="size-3.5 rounded-full border-2" style={{ borderColor: look.colors.empty }} />
                      </span>
                      <span className="w-full truncate text-xs">{look.name}</span>
                    </button>
                  );
                })}
              </div>
              <div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    set({ displayName: "" });
                    setStyle({ colors: offered[0].colors, ...(!brand.has_logo && style.stamp === "logo" && { stamp: "icon" }) });
                    if (brand.has_logo) void takeBrandLogo();
                    else put("logo", null);
                  }}
                >
                  Reset to brand
                </Button>
                <p className="mt-2 text-xs text-muted-foreground">Brings back the brand&apos;s name, logo and colors. The rest stays</p>
              </div>
            </Group>
            <Group>
              <PictureField
                id="card-logo"
                brandId={brand.id}
                kind="logo"
                label="Logo"
                picture={pictures.logo}
                behind={logoBackground}
                hint="Google Wallet cuts it to a circle"
                onPick={(picked) => put("logo", picked)}
              >
                {brand.has_logo && (
                  <Button type="button" variant="ghost" size="sm" onClick={() => void takeBrandLogo()}>
                    Use the brand&apos;s logo
                  </Button>
                )}
              </PictureField>
            </Group>
            <Group title="Colors">
              <div className="flex flex-col">
                <ColorField
                  id="card-colors.background"
                  label="Card"
                  value={colors.background}
                  colors={brand.colors}
                  error={problems["colors.background"]}
                  onChange={(color) => setColor("background", color)}
                />
                <ColorField
                  id="card-colors.text"
                  label="Text"
                  value={colors.text}
                  colors={brand.colors}
                  hint="Google Wallet picks its own text color"
                  error={problems["colors.text"]}
                  check={checkContrast(colors.text, TEXT_CONTRAST, colors.background)}
                  least={TEXT_CONTRAST}
                  onChange={(color) => setColor("text", color)}
                />
                <ColorField
                  id="card-colors.label"
                  label="Labels"
                  value={colors.label}
                  colors={brand.colors}
                  hint="Google Wallet picks its own label color"
                  error={problems["colors.label"]}
                  check={checkContrast(colors.label, TEXT_CONTRAST, colors.background)}
                  least={TEXT_CONTRAST}
                  onChange={(color) => setColor("label", color)}
                />
                {stampColorShows && (
                  <ColorField
                    id="card-colors.stamp"
                    label="Stamps"
                    value={colors.stamp}
                    colors={brand.colors}
                    hint={onStamp.length > 0 ? "It has to stand out from the background and leave the picture on it easy to see" : undefined}
                    error={problems["colors.stamp"]}
                    check={stampCheck}
                    least={STAMP_CONTRAST}
                    onChange={(color) => setColor("stamp", color)}
                  />
                )}
                {style.empty === "outline" && (
                  <ColorField
                    id="card-colors.empty"
                    label="Places without a stamp"
                    value={colors.empty}
                    colors={brand.colors}
                    error={problems["colors.empty"]}
                    onChange={(color) => setColor("empty", color)}
                  />
                )}
              </div>
            </Group>
            <Group title="Behind the stamps">
              <Choice
                id="card-background"
                label="Background"
                value={style.background}
                options={[
                  { value: "color", label: "Card color" },
                  { value: "picture", label: "Picture" },
                  { value: "design", label: "Design" },
                ]}
                error={problems.background}
                onChange={(next) => setStyle({ background: next })}
              />
              {style.background === "picture" && (
                <PictureField
                  id="card-background-picture"
                  brandId={brand.id}
                  kind="background"
                  label="Background picture"
                  picture={pictures.background}
                  hint="Google Wallet shows more of its height than Apple Wallet"
                  onPick={(picked) => {
                    put("background", picked);
                    set({ design: null });
                  }}
                />
              )}
              {style.background === "design" && (
                <Field data-invalid={drawFailed ? true : undefined}>
                  <FieldTitle>Design</FieldTitle>
                  <div className="flex flex-wrap items-center gap-2">
                    {card.design && source && <span className="mr-2 max-w-full truncate text-sm">{source.name}</span>}
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={drawing !== null}
                      aria-busy={drawing !== null}
                      onClick={() => setChoosing(true)}
                    >
                      {drawing ? "Drawing" : card.design ? "Choose another" : "Choose a design"}
                    </Button>
                    {outdated && !drawing && (
                      <Button type="button" variant="outline" size="sm" onClick={() => draw(source)}>
                        Update from design
                      </Button>
                    )}
                  </div>
                  {drawFailed ? (
                    <FieldError>The design could not be made into a picture. Try again in a moment</FieldError>
                  ) : (
                    <FieldDescription>
                      {outdated
                        ? "The design has changed since. The card keeps its copy until you update it"
                        : "The card keeps a copy, so later changes to the design stay out of it"}
                    </FieldDescription>
                  )}
                </Field>
              )}
              {picture && (
                <>
                  <ColorField
                    id="card-colors.overlay"
                    label="Overlay"
                    value={colors.overlay}
                    colors={brand.colors}
                    hint="Laid over the picture so the stamps are easy to see"
                    error={problems["colors.overlay"]}
                    onChange={(color) => setColor("overlay", color)}
                  />
                  <Slider
                    label="Overlay strength"
                    value={style.overlayOpacity}
                    min={0}
                    max={100}
                    step={5}
                    shown={`${style.overlayOpacity} %`}
                    onChange={(overlayOpacity) => setStyle({ overlayOpacity })}
                  />
                </>
              )}
            </Group>
          </TabsContent>
          <TabsContent value="stamps" className={panel}>
            <Group>
              <Choice
                id="card-stamp"
                label="Stamp"
                value={style.stamp}
                options={[
                  { value: "icon", label: "Icon" },
                  ...(pictures.logo ? [{ value: "logo" as const, label: "Logo" }] : []),
                  { value: "picture", label: "Own picture" },
                ]}
                error={problems.stamp}
                onChange={(stamp) => setStyle({ stamp })}
              />
              {style.stamp === "icon" && (
                <div role="group" aria-label="Icon" className="-mt-2 grid grid-cols-7 gap-1">
                  {icons.map((name) => {
                    const { label, icon: Icon } = stampIcons[name];
                    return (
                      <Button
                        key={name}
                        type="button"
                        size="icon"
                        variant={style.icon === name ? "default" : "ghost"}
                        className="w-full"
                        aria-pressed={style.icon === name}
                        aria-label={label}
                        title={label}
                        onClick={() => setStyle({ icon: name })}
                      >
                        <Icon />
                      </Button>
                    );
                  })}
                </div>
              )}
              {style.stamp === "picture" && (
                <PictureField
                  id="card-stamp-picture"
                  brandId={brand.id}
                  kind="stamp"
                  label="Stamp picture"
                  picture={pictures.stamp}
                  behind={style.shape === "none" ? colors.background : colors.stamp}
                  hint="A picture with a see-through background sits inside the shape, and any other fills it"
                  onPick={(picked) => put("stamp", picked)}
                />
              )}
              <Choice
                label="Shape"
                value={style.shape}
                options={[
                  { value: "circle", label: "Circle" },
                  { value: "rounded", label: "Rounded" },
                  { value: "square", label: "Square" },
                  { value: "none", label: "None" },
                ]}
                onChange={(shape) => setStyle({ shape })}
              />
              <Choice
                id="card-empty"
                label="Places without a stamp"
                value={style.empty}
                options={[
                  { value: "outline", label: "Outline" },
                  { value: "faded", label: "Faded stamp" },
                  { value: "picture", label: "Own picture" },
                ]}
                error={problems.empty}
                onChange={(empty) => setStyle({ empty })}
              />
              {style.empty === "picture" && (
                <PictureField
                  id="card-empty-picture"
                  brandId={brand.id}
                  kind="empty"
                  label="Picture for empty places"
                  picture={pictures.empty}
                  behind={colors.background}
                  onPick={(picked) => put("empty", picked)}
                />
              )}
              <Choice
                label="Rows"
                value={style.rows}
                options={[
                  { value: "auto", label: "Automatic" },
                  { value: "one", label: "One" },
                  { value: "two", label: "Two" },
                ]}
                hint="Automatic makes the stamps as large as each wallet allows"
                onChange={(rows) => setStyle({ rows })}
              />
              <Choice
                label="Alignment"
                value={style.align}
                options={[
                  { value: "left", label: "Left", shown: <AlignLeftIcon /> },
                  { value: "center", label: "Center", shown: <AlignCenterIcon /> },
                  { value: "right", label: "Right", shown: <AlignRightIcon /> },
                ]}
                onChange={(align) => setStyle({ align })}
              />
              <Slider label="Size" value={style.size} min={MIN_SIZE} max={100} step={5} shown={`${style.size} %`} onChange={(size) => setStyle({ size })} />
            </Group>
          </TabsContent>
          <TabsContent value="reward" className={panel}>
            <Group>
              <TextField
                id="card-reward"
                name="reward"
                label="What a full card earns"
                placeholder={card.locale === "ro" ? "O cafea gratuită" : "A free coffee"}
                value={card.reward}
                onChange={(e) => set({ reward: e.target.value })}
                error={problems.reward}
              />
              <div className="grid gap-5 sm:grid-cols-2">
                <Field>
                  <FieldLabel htmlFor="card-stampsRequired">Stamps to fill a card</FieldLabel>
                  <Pick
                    id="card-stampsRequired"
                    items={stampCounts.map((n) => ({ value: n, label: n }))}
                    value={String(card.stampsRequired)}
                    onChange={(value) => set({ stampsRequired: Number(value) })}
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="card-dailyLimit">Most stamps in a day</FieldLabel>
                  <Pick
                    id="card-dailyLimit"
                    items={dailyLimits}
                    value={card.dailyLimit === null ? "none" : String(card.dailyLimit)}
                    onChange={(value) => set({ dailyLimit: value === "none" ? null : Number(value) })}
                  />
                </Field>
              </div>
              {customers.inRound > 0 && (
                <FieldDescription role="status">
                  {customers.inRound === 1 ? "1 customer is" : `${customers.inRound} customers are`} part of the way to a reward. They finish with the stamps
                  and the reward they started with, and get the new ones after
                </FieldDescription>
              )}
            </Group>
          </TabsContent>
          <TabsContent value="texts" className={panel}>
            <Group title="Card">
              <TextField
                id="card-displayName"
                name="displayName"
                label="Name on the card"
                placeholder={brand.name}
                value={card.displayName}
                onChange={(e) => set({ displayName: e.target.value })}
                hint={long(brandName, googleLimits.displayName) ?? `Leave it empty to use ${brand.name}`}
                error={problems.displayName}
              />
              <TextField
                id="card-name"
                name="name"
                label="Card name"
                value={card.name}
                onChange={(e) => set({ name: e.target.value })}
                hint={long(card.name, googleLimits.name)}
                error={problems.name}
              />
              <Field>
                <FieldLabel htmlFor="card-locale">Language</FieldLabel>
                <Pick id="card-locale" items={languages} value={card.locale} onChange={(value) => setCard((c) => inLocale(c, value as Locale))} />
                <FieldDescription>The language of the card and of the pages customers open</FieldDescription>
              </Field>
            </Group>
            <Group title="Words on the card">
              <div className="grid gap-5 sm:grid-cols-2">
                <TextField
                  id="card-texts.stamps"
                  name="stamps"
                  label="Label for stamps"
                  value={texts.stamps}
                  onChange={(e) => setTexts({ stamps: e.target.value })}
                  hint={long(texts.stamps, googleLimits.label)}
                  error={problems["texts.stamps"]}
                />
                <TextField
                  id="card-texts.rewards"
                  name="rewards"
                  label="Label for rewards"
                  value={texts.rewards}
                  onChange={(e) => setTexts({ rewards: e.target.value })}
                  hint={long(texts.rewards, googleLimits.label)}
                  error={problems["texts.rewards"]}
                />
              </div>
              <TextField
                id="card-texts.earned"
                name="earned"
                label="Message when a card is full"
                value={texts.earned}
                onChange={(e) => setTexts({ earned: e.target.value })}
                error={problems["texts.earned"]}
              />
            </Group>
            <Group title="For the customer">
              <Field data-invalid={problems["texts.terms"] ? true : undefined}>
                <FieldLabel htmlFor="card-texts.terms">Terms</FieldLabel>
                <Textarea
                  id="card-texts.terms"
                  rows={4}
                  value={texts.terms}
                  aria-invalid={problems["texts.terms"] ? true : undefined}
                  onChange={(e) => setTexts({ terms: e.target.value })}
                />
                {problems["texts.terms"] ? (
                  <FieldError>{problems["texts.terms"]}</FieldError>
                ) : (
                  <FieldDescription className="tabular-nums">
                    Customers accept them when they take a card. {[...texts.terms].length} of {limits.terms} characters
                  </FieldDescription>
                )}
              </Field>
              <TextField
                id="card-texts.contact"
                name="contact"
                label="Contact"
                placeholder="Strada Lungă 12, Brașov, 0268 000 000"
                value={texts.contact}
                onChange={(e) => setTexts({ contact: e.target.value })}
                error={problems["texts.contact"]}
              />
              <Field data-invalid={problems["texts.operator"] ? true : undefined}>
                <FieldLabel htmlFor="card-texts.operator">Who answers for customers&apos; data</FieldLabel>
                <Textarea
                  id="card-texts.operator"
                  rows={2}
                  placeholder="Company name, address, email"
                  value={texts.operator}
                  aria-invalid={problems["texts.operator"] ? true : undefined}
                  onChange={(e) => setTexts({ operator: e.target.value })}
                />
                {problems["texts.operator"] ? (
                  <FieldError>{problems["texts.operator"]}</FieldError>
                ) : (
                  <FieldDescription>
                    Shown on the page that tells customers what is kept about them, which they can open before they take a card
                  </FieldDescription>
                )}
              </Field>
              <Field>
                <FieldTitle>Links</FieldTitle>
                {texts.links.length > 0 && (
                  <ul className="flex flex-col gap-3">
                    {texts.links.map((link, i) => {
                      const problem = problems[`texts.links.${i}`];
                      const change = (patch: Partial<typeof link>) => setTexts({ links: texts.links.map((l, j) => (j === i ? { ...l, ...patch } : l)) });
                      return (
                        <li key={i} className="flex flex-col gap-1">
                          <div className="flex flex-wrap items-center gap-2 sm:flex-nowrap">
                            <Input
                              id={`card-texts.links.${i}`}
                              aria-label={`Name of link ${i + 1}`}
                              placeholder="Menu"
                              value={link.label}
                              aria-invalid={problem ? true : undefined}
                              onChange={(e) => change({ label: e.target.value })}
                              className="basis-40"
                            />
                            <Input
                              aria-label={`Address of link ${i + 1}`}
                              placeholder="https://"
                              inputMode="url"
                              value={link.url}
                              aria-invalid={problem ? true : undefined}
                              onChange={(e) => change({ url: e.target.value })}
                              className="min-w-0 flex-1 basis-48"
                            />
                            <Button
                              type="button"
                              variant="ghost"
                              size="icon"
                              aria-label={`Remove link ${i + 1}`}
                              onClick={() => setTexts({ links: texts.links.filter((_, j) => j !== i) })}
                            >
                              <XIcon />
                            </Button>
                          </div>
                          {problem && <FieldError>{problem}</FieldError>}
                        </li>
                      );
                    })}
                  </ul>
                )}
                <div>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={texts.links.length >= MAX_LINKS}
                    onClick={() => setTexts({ links: [...texts.links, { label: "", url: "" }] })}
                  >
                    <PlusIcon data-icon="inline-start" />
                    Add link
                  </Button>
                </div>
              </Field>
            </Group>
          </TabsContent>
        </Tabs>
      </div>

      <DesignPicker brandId={brand.id} open={choosing} onOpenChange={setChoosing} onPick={draw} />
      {drawing && (
        <DesignPicture
          key={drawing.id}
          brandId={brand.id}
          fonts={brand.fonts}
          designId={drawing.id}
          onDone={({ picture, version }) => {
            put("background", picture);
            set({ design: { id: drawing.id, version } });
            setSource({ ...drawing, version });
            setDrawing(null);
          }}
          onFail={() => {
            setDrawing(null);
            setDrawFailed(true);
          }}
        />
      )}

      <AlertDialog open={confirming} onOpenChange={setConfirming}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              Change {customers.cards === 1 ? "1 customer's card" : `${customers.cards.toLocaleString("en-GB")} customers' cards`}
            </AlertDialogTitle>
            <AlertDialogDescription>
              Cards already in Google Wallet and Apple Wallet take the new look by themselves, without a notification.
              {roundChanged &&
                customers.inRound > 0 &&
                " Customers part of the way to a reward keep the stamps and the reward they started with until they earn it."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <Button disabled={pending} aria-busy={pending} onClick={send}>
              Save card
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </form>
  );
}

/** Settings that belong together, set apart from the ones before by a hairline. */
function Group({ title, note, children }: { title?: string; note?: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-5 border-b py-6 first:pt-4 last:border-b-0">
      {title && (
        <div>
          <h2 className="text-sm font-semibold">{title}</h2>
          {note && <p className="text-xs text-pretty text-muted-foreground">{note}</p>}
        </div>
      )}
      {children}
    </section>
  );
}

/** A word about a text that Google Wallet may cut short on a small phone. */
const long = (text: string, most: number) => ([...text.trim()].length > most ? `Google Wallet may show only the first ${most} characters` : undefined);

function Pick({ id, items, value, onChange }: { id: string; items: { value: string; label: string }[]; value: string; onChange: (value: string) => void }) {
  return (
    <Select items={items} value={value} onValueChange={(next) => next && onChange(next)}>
      <SelectTrigger id={id} className="w-full">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {items.map((item) => (
          <SelectItem key={item.value} value={item.value}>
            {item.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
