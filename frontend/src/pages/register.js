import Link from 'next/link';
import RegisterForm from '../components/auth/RegisterForm';

export default function RegisterPage() {
  return (
    <div className="min-h-screen bg-[#f7f9fb] p-16">
      <div className="mx-auto grid w-full max-w-[1200px] grid-cols-1 items-center gap-16 lg:grid-cols-2">
        {/* Left / Brand section */}
        <div className="hidden flex-col gap-6 lg:flex">
          <h1 className="text-[48px] font-bold leading-[56px] tracking-tight text-[#191c1e]">
            Connect with a brighter community.
          </h1>

          <p className="max-w-xl text-lg leading-7 text-[#545f73]">
            Join Lumina Social today and start sharing your moments with
            people who matter. Discover new friends, share your passions,
            and engage in meaningful conversations.
          </p>

          <div className="mt-4 flex gap-8">
            <div className="flex flex-col gap-2">
              <span className="text-3xl font-bold text-[#ffc107]">
                1M+
              </span>
              <span className="text-sm font-semibold text-[#545f73]">
                Active Users
              </span>
            </div>

            <div className="flex flex-col gap-2">
              <span className="text-3xl font-bold text-[#ffc107]">
                50k+
              </span>
              <span className="text-sm font-semibold text-[#545f73]">
                Communities
              </span>
            </div>
          </div>
        </div>

        {/* Register card */}
        <div className="mx-auto w-full max-w-2xl rounded-xl border border-[#f1f5f9] bg-white p-6 shadow-[0px_8px_30px_rgba(30,41,59,0.08)] sm:p-8 lg:p-10">
          {/* Mobile heading */}
          <div className="mb-8 lg:hidden">
            <h1 className="mb-2 text-2xl font-bold text-[#191c1e]">
              Create an account
            </h1>

            <p className="text-base text-[#545f73]">
              Join Lumina Social today.
            </p>
          </div>

          {/* Desktop heading */}
          <div className="mb-8 hidden lg:block">
            <h2 className="mb-2 text-[32px] font-bold leading-10 tracking-tight text-[#191c1e]">
              Create an account
            </h2>

            <p className="text-base text-[#545f73]">
              Fill in your details below to get started.
            </p>
          </div>

          <RegisterForm />

          <p className="mt-6 text-center text-base text-[#545f73]">
            Already have an account?{' '}
            <Link
              href="/login"
              className="font-semibold text-[#ffc107] hover:underline"
            >
              Log in
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
}