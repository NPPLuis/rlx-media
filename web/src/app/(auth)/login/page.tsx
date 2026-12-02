import type { Metadata } from "next";
import Link from "next/link";

import { SignInForm } from "../forms";

export const metadata: Metadata = { title: "Sign in, rlx media" };

export default function SignInPage() {
  return (
    <>
      <div className="mb-8 text-center">
        <h1 className="text-2xl font-semibold tracking-tight">Sign in</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          New to rlx media?{" "}
          <Link href="/register" className="text-foreground underline underline-offset-4">
            Create an account
          </Link>
        </p>
      </div>
      <SignInForm />
    </>
  );
}
