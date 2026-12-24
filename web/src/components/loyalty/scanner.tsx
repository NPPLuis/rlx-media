"use client";

import { useEffect, useRef, useState } from "react";
import { CameraIcon, ScanQrCodeIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { scannedCode, typedCode } from "@/lib/loyalty/codes";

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

  return (
    <div className="flex flex-col gap-6">
      {camera ? (
        <div className="flex flex-col gap-3">
          <video ref={video} muted playsInline aria-label="Camera" className="aspect-square w-full rounded-xl bg-muted object-cover" />
          <p role="status" className="text-center text-sm text-muted-foreground">
            {notice ?? (showing ? "Hold the QR code of the customer's card in front of the camera" : "Starting the camera")}
          </p>
          <Button type="button" variant="outline" size="lg" className="h-12 w-full" onClick={() => setCamera(false)}>
            Close the camera
          </Button>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          <Button
            type="button"
            size="lg"
            className="h-14 w-full text-base"
            onClick={() => {
              setNotice(undefined);
              setCamera(true);
            }}
          >
            <ScanQrCodeIcon data-icon="inline-start" />
            Scan a card
          </Button>
          <p role="status" className="text-sm text-muted-foreground empty:hidden">
            {notice}
          </p>
          {noCamera && (
            <Button type="button" variant="outline" size="lg" className="h-12 w-full" onClick={() => photo.current?.click()}>
              <CameraIcon data-icon="inline-start" />
              Take a photo of the code
            </Button>
          )}
        </div>
      )}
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
        <Field data-invalid={typedProblem ? true : undefined}>
          <FieldLabel htmlFor="card-code">Or type the code under it</FieldLabel>
          <div className="flex gap-2">
            <Input
              id="card-code"
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              placeholder="K7MP 3XQA"
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
              maxLength={20}
              aria-invalid={typedProblem ? true : undefined}
              aria-describedby={typedProblem ? "card-code-error" : undefined}
              className="h-11 font-mono uppercase"
            />
            <Button type="submit" variant="outline" className="h-11 px-4">
              Find card
            </Button>
          </div>
          {typedProblem && <FieldError id="card-code-error">{typedProblem}</FieldError>}
        </Field>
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
