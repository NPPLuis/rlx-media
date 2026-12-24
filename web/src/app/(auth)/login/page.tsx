import type { Metadata } from "next";
import Link from "next/link";

import { SignInForm } from "../forms";

export const metadata: Metadata = { title: "Sign in, rlx media" };

export default function SignInPage() {
  return (
    <>
      <div className="mb-10 text-center">
        <h1 className="text-4xl font-semibold">Sign in</h1>
        <p className="mt-3 text-muted-foreground">
          New to rlx media?{" "}
          <Link href="/register" className="text-link underline-offset-4 hover:underline">
            Create an account
          </Link>
        </p>
      </div>
      <SignInForm />
    </>
  );
}
