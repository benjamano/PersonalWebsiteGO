// Loads and plays <video data-lazy-video> elements only when they come near the
// viewport, and pauses them when they scroll away. Without this, every autoplay
// video on the page downloads at once, because browsers ignore preload="none"
// when autoplay is set.
(function () {
    const videos = document.querySelectorAll('video[data-lazy-video]');
    const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    function load(video) {
        if (video.dataset.loaded) return;
        video.querySelectorAll('source[data-src]').forEach((s) => { s.src = s.dataset.src; });
        video.load();
        video.dataset.loaded = '1';
    }

    if (!('IntersectionObserver' in window)) {
        videos.forEach((v) => { load(v); if (!reduceMotion) v.play().catch(() => {}); });
        return;
    }

    const observer = new IntersectionObserver((entries) => {
        entries.forEach((entry) => {
            const video = entry.target;
            if (entry.isIntersecting) {
                load(video);
                if (!reduceMotion) video.play().catch(() => {});
            } else if (video.dataset.loaded) {
                video.pause();
            }
        });
    }, { rootMargin: '200px 0px' });

    videos.forEach((v) => observer.observe(v));
})();
