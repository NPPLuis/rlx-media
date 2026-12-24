"use client";

import { useEffect, useId, useRef, useState } from "react";
import { CameraIcon, ScanQrCodeIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { RowInput, rowFocus } from "@/components/ui/list";
import { scannedCode, typedCode } from "@/lib/loyalty/codes";
import { cn } from "@/lib/utils";

/** How long the camera rests between two looks, in milliseconds. */
const EVERY = 160;
const NOT_A_CARD = "This QR code is not of a loyalty card";

type Detector = { detect: (source: CanvasImageSource) => Promise<{ rawValue: string }[]> };
type DetectorClass = { new (options: { formats: string[] }): Detector; getSupportedFormats: () => Promise<string[]> };

/**
 * Makes a function that reads the QR code in a picture. It uses the browser's
 * own detector where there is one, as in Chrome on Android, and otherwise jsQR,
 * which is only downloaded then.
 */
async function newReader(): Promise<(picture: HTMLVideoElement | ImageBitmap) => Promise<string | null>> {
  const native = (globalThis as { BarcodeDetector?: DetectorClass }).BarcodeDetector;
  if (native && (await native.getSupportedFormats().catch((): string[] => [])).includes("qr_code")) {
    const detector = new native({ formats: ["qr_code"] });
    return async (picture) => (await detector.detect(picture))[0]?.rawValue ?? null;
  }
  const { default: jsQR } = await import("jsqr");
  const context = document.createElement("canvas").getContext("2d", { willReadFrequently: true })!;
  return async (picture) => {
    const live = picture instanceof HTMLVideoElement;
    const [width, height] = live ? [picture.videoWidth, picture.videoHeight] : [picture.width, picture.height];
    // A frame has to be read quickly. A photo gets a closer look, as there is only one.
    const scale = Math.min(1, (live ? 720 : 1200) / Math.max(width, height));
    const { canvas } = context;
    canvas.width = Math.max(1, Math.round(width * scale));
    canvas.height = Math.max(1, Math.round(height * scale));
    context.drawImage(picture, 0, 0, canvas.width, canvas.height);
    const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
    return jsQR(data, canvas.width, canvas.height, { inversionAttempts: live ? "dontInvert" : "attemptBoth" })?.data ?? null;
  };
}

/** Finds a card by its code: with the camera, with a photo where the camera cannot be used, or typed. */
export function Scanner({ onCode, startWithCamera = false }: { onCode: (code: string) => void; startWithCamera?: boolean }) {
  const [camera, setCamera] = useState(startWithCamera);
  const [showing, setShowing] = useState(false);
  const [notice, setNotice] = useState<string>();
  // Set once the camera could not be used, to offer a photo instead.
  const [noCamera, setNoCamera] = useState(false);
  const [typed, setTyped] = useState("");
  const [typedProblem, setTypedProblem] = useState<string>();
  const field = useId();
  const video = useRef<HTMLVideoElement>(null);
  const photo = useRef<HTMLInputElement>(null);

  const found = useRef(onCode);
  useEffect(() => {
    found.current = onCode;
  }, [onCode]);

  useEffect(() => {
    if (!camera) return;
    let live = true;
    let stream: MediaStream | undefined;
    let timer: ReturnType<typeof setTimeout>;
    const stop = () => stream?.getTracks().forEach((track) => track.stop());
    const giveUp = (reason: string) => {
      setNotice(reason);
      setNoCamera(true);
      setCamera(false);
    };

    const run = async () => {
      // Browsers only open the camera on secure pages.
      if (!navigator.mediaDevices?.getUserMedia) return giveUp("The camera cannot be used on this page. Take a photo of the code or type it");
      try {
        stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: { ideal: "environment" } }, audio: false });
      } catch (error) {
        if (!live) return;
        return giveUp(
          error instanceof DOMException && error.name === "NotAllowedError"
            ? "The camera is blocked. Allow it in the browser's settings, take a photo of the code or type it"
            : "No camera was found. Take a photo of the code or type it",
        );
      }
      // Closed while the camera was starting.
      if (!live) return stop();
      const picture = video.current!;
      picture.srcObject = stream;
      await picture.play().catch(() => undefined);
      const read = await newReader();
      const look = async () => {
        if (!live) return;
        if (picture.videoWidth > 0) {
          setShowing(true);
          const text = await read(picture).catch(() => null);
          if (!live) return;
          const code = text === null ? null : scannedCode(text);
          if (code) {
            navigator.vibrate?.(60);
            setCamera(false);
            found.current(code);
            return;
          }
          if (text !== null) setNotice(NOT_A_CARD);
        }
        timer = setTimeout(look, EVERY);
      };
      await look();
    };
    void run();

    // The camera never stays on behind another tab or a locked screen.
    const onHide = () => document.hidden && setCamera(false);
    document.addEventListener("visibilitychange", onHide);
    return () => {
      live = false;
      clearTimeout(timer);
      stop();
      setShowing(false);
      document.removeEventListener("visibilitychange", onHide);
    };
  }, [camera]);

  const readPhoto = async (file: File) => {
    setNotice(undefined);
    try {
      const text = await (await newReader())(await createImageBitmap(file));
      const code = text === null ? null : scannedCode(text);
      if (code) onCode(code);
      else setNotice(text === null ? "There is no QR code in the photo. Move closer to the customer's screen and try again" : NOT_A_CARD);
    } catch {
      setNotice("The photo could not be read. Try again or type the code");
    }
  };

  const open = () => {
    setNotice(undefined);
    setCamera(true);
  };

  return (
    <div className="flex flex-1 flex-col gap-6">
      <div className="flex flex-col gap-4">
        {camera ? (
          <div className="relative overflow-hidden rounded-3xl bg-muted">
            <video ref={video} muted playsInline aria-label="Camera" className="aspect-square w-full object-cover" />
            {/* Where the code goes. */}
            <svg viewBox="0 0 100 100" aria-hidden="true" fill="none" className="absolute inset-[17%] stroke-white" strokeWidth="1.6" strokeLinecap="round">
              <path d="M1 18V11A10 10 0 0 1 11 1H18M82 1H89A10 10 0 0 1 99 11V18M99 82V89A10 10 0 0 1 89 99H82M18 99H11A10 10 0 0 1 1 89V82" />
            </svg>
          </div>
        ) : (
          <button
            type="button"
            onClick={open}
            className="surface flex aspect-square w-full flex-col items-center justify-center gap-5 rounded-3xl transition-colors hover:bg-secondary active:bg-secondary"
          >
            <ScanQrCodeIcon className="size-20 text-link" />
            <span className="text-lg font-semibold">Scan a card</span>
          </button>
        )}
        <p role="status" className="text-center text-sm text-pretty text-muted-foreground empty:hidden">
          {notice ?? (camera ? (showing ? "Hold the QR code of the customer's card in front of the camera" : "Starting the camera") : null)}
        </p>
        {camera && (
          <Button type="button" variant="outline" size="lg" className="w-full" onClick={() => setCamera(false)}>
            Close the camera
          </Button>
        )}
        {!camera && noCamera && (
          <Button type="button" variant="outline" size="lg" className="w-full" onClick={() => photo.current?.click()}>
            <CameraIcon data-icon="inline-start" />
            Take a photo of the code
          </Button>
        )}
      </div>
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          const code = typedCode(typed);
          setTypedProblem(code ? undefined : "Type the 8 letters and digits under the QR code");
          if (!code) return;
          setCamera(false);
          onCode(code);
        }}
      >
        <label htmlFor={field} className="block px-4 pb-2 text-xs text-muted-foreground">
          Or type the code under it
        </label>
        <div className={cn("surface flex items-center gap-2 py-2 pr-2 pl-4", rowFocus)}>
          <RowInput
            id={field}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            placeholder="K7MP 3XQA"
            autoComplete="off"
            autoCapitalize="characters"
            spellCheck={false}
            maxLength={20}
            aria-invalid={typedProblem ? true : undefined}
            aria-describedby={typedProblem ? `${field}-error` : undefined}
            className="flex-1 tracking-wider uppercase tabular-nums pointer-coarse:h-11"
          />
          <Button type="submit" variant="outline">
            Find card
          </Button>
        </div>
        {typedProblem && (
          <p id={`${field}-error`} role="alert" className="px-4 pt-2 text-xs text-destructive">
            {typedProblem}
          </p>
        )}
      </form>
      <input
        ref={photo}
        type="file"
        accept="image/*"
        capture="environment"
        className="sr-only"
        tabIndex={-1}
        aria-hidden="true"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (file) void readPhoto(file);
        }}
      />
    </div>
  );
}
