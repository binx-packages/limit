// The cases of speed.bx with governor.
use governor::{DefaultDirectRateLimiter, DefaultKeyedRateLimiter, Quota, RateLimiter};
use std::num::NonZeroU32;
use std::time::{Duration, Instant};

const CALLS: usize = 4_000_000;

fn measure(what: &str, allow: impl Fn(&String) -> bool + Sync, keys: &[String], workers: usize) {
    let start = Instant::now();
    let passed: usize = std::thread::scope(|s| {
        let all: Vec<_> = (0..workers)
            .map(|_| {
                s.spawn(|| {
                    let (mut n, mut k) = (0, 0);
                    for _ in 0..CALLS / workers {
                        n += allow(&keys[k]) as usize;
                        k += 1;
                        if k == keys.len() {
                            k = 0;
                        }
                    }
                    n
                })
            })
            .collect();
        all.into_iter().map(|h| h.join().unwrap()).sum()
    });
    let ns = start.elapsed().as_nanos() as f64 / CALLS as f64;
    println!("{what}|governor|{ns:.1}|{passed}");
}

fn main() {
    let most = NonZeroU32::new(10_000_000).unwrap();
    let wide = Quota::with_period(Duration::from_micros(8_640)).unwrap().allow_burst(most);
    let day = Quota::with_period(Duration::from_secs(86_400)).unwrap();
    let keys: Vec<String> = (0..10_000).map(|i| format!("visitor {i}")).collect();
    let ana = vec!["ana".to_string()];
    let one = |q| -> DefaultDirectRateLimiter { RateLimiter::direct(q) };
    let many = || -> DefaultKeyedRateLimiter<String> { RateLimiter::keyed(wide) };

    let l = one(wide);
    measure("one limiter, passes", |_| l.check().is_ok(), &ana, 1);
    let l = one(day);
    measure("one limiter, refused", |_| l.check().is_ok(), &ana, 1);
    let m = many();
    measure("10,000 keys", |k| m.check_key(k).is_ok(), &keys, 1);
    let l = one(wide);
    measure("8 at once, one limiter", |_| l.check().is_ok(), &ana, 8);
    let l = one(day);
    measure("8 at once, one limiter, refused", |_| l.check().is_ok(), &ana, 8);
    let m = many();
    measure("8 at once, 10,000 keys", |k| m.check_key(k).is_ok(), &keys, 8);
}
