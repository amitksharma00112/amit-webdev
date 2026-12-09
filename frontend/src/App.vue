<template>
  <div class="min-h-screen bg-white text-slate-800">
    <header class="border-b border-slate-200">
      <nav class="mx-auto flex max-w-4xl items-center justify-between px-6 py-4">
        <RouterLink to="/" class="text-lg font-bold text-slate-900">amit-webdev</RouterLink>
        <div class="flex gap-6 text-sm font-medium text-slate-600">
          <RouterLink to="/" active-class="text-blue-600 font-semibold">Home</RouterLink>
          <RouterLink to="/learn" active-class="text-blue-600 font-semibold">Learn Go</RouterLink>
          <RouterLink to="/about" active-class="text-blue-600 font-semibold">About</RouterLink>
          <RouterLink to="/contact" active-class="text-blue-600 font-semibold">Contact</RouterLink>
        </div>
      </nav>
    </header>

    <main class="mx-auto max-w-4xl px-6 py-10">
      <RouterView />
    </main>
  </div>
</template>