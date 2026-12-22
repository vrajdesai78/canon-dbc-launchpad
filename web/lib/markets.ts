import childBurns from "./child-burns.json"
export const reef = "E8p2wdtoyErv6io1G1GqH6nQ2rJ3ShJgReEcJqFbLjhm"
export const treasury = "DjYdSSekAf3JXmCQTmZrQHZZV1aWCRzQo8LX9uhEN58h"
type BurnReceipt = {
  signature: string
  amount: number
  label: string
  slot?: number
  gross?: number
}
export const burnReceipts: Record<string, BurnReceipt[]> = {
  ...childBurns,
  [reef]: [
    {
      signature:
        "vR2gugdhCSh1LWPMeLhiqiW3CEDF7Sj8tqZXvKxHzwmLPQFAxX5qALo9ULrNm7eNVkK2JovcV2vTZ8jyXw3bMLt",
      amount: 821839,
      label: "Bonding curve",
      slot: 535221952,
      gross: 1643678,
    },
    {
      signature:
        "2tL4wKah679yG3DEx9Lurp7WuLPsvJ1aEFkYm8eGouWgo8VTT4aqSEsCrYDvYu5HSc2ocxdvyJMPXxuPDeeK5BR9",
      amount: 10961,
      label: "DAMM v2",
      slot: 535222722,
      gross: 21923,
    },
  ],
}
export const lockReceipt =
  "2ZRTf3pgThgov3pJxTzMK9rJSE3V7bFvhaEGqmpcCA7AHXharMamP2HuRtFJqMJbQnVtMdPC8Vhgm6EpcdxAg68s"
export const tide = "HCfvqQtAs7nrJ8BfaFNkaRqWMtiLiEn84qZYxB3mKL7A"
export const trial = "AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5"
export const migrations: Record<string, string> = {
  "4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE":
    "3u1KN9XaoemptDJ4EWUVewTUfa63iRq2tHUwWxgTGeY7qoAgYyqSQBB97GVVD1gEJeYt27urpN45Jkm4TsLzPstK",
  "5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD":
    "4zV8VbpgRU3FpkHyG3vpRGymvj92GqTPzuDW3pxTkascUWWhTi128GzF2Vq1sJ9985FFKDJ9yN6k1TqXgCbLecq",
  [reef]:
    "4Wxz4mhMhzpYqpmjsfPYtt5e3NncxGRkEYhxkvroEMXoczczD7fdicDQM9tgU3kK5xCerb7Z8FL7vLH73csxCD1q",
  [trial]:
    "42oQKDiVyUHEaERbTfGPkoMTM5oFahhKzUukMrWK8zpfGZV8RaBEPDMTwCs6q2qFGrijpDGcgwYFywvSLQfr43UR",
  [tide]:
    "34pYKfkjXRvkAE1TtJqwM7Vr6AbQybMARYK5VePafWoafQpS2QguvTsm6NFgiwP1MMv1L9mAyv8wv5E3spFe5uL1",
}
export const covers: Record<string, string> = {
  [tide]: "0 0",
  [trial]: "100% 100%",
  "4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE": "100% 0",
  "5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD": "0 100%",
}
export const silverKey =
  "f05752eaa106f6a363cdce23f5f38f0d0b9b03cf2bcbd7ccfb40fff000f9f803"

export const parentMints: Record<string, string> = {
  TIDE: tide,
  NOTES: "4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE",
  PROOF: "5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD",
  CANON: trial,
}
export const pairArt: Record<string, string> = {
  FkoymzFxBRv9mX2pPwL3HpGe4639mQG9i9qqspWGkwgr: "/INK.svg",
  BRK6kPXpS4sMuxQZM3YXhVAnN4U59uNN2DPhqjxxwknT: "/LENS.svg",
  "938TWntug5KqmCXnikzTXpcHF8MLgbQ8kU43YPsNZr8m": "/ECHO.svg",
}
