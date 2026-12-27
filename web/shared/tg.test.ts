import { afterEach, expect, it, vi } from "vitest";
import { tg } from "./tg";

afterEach(() => vi.unstubAllGlobals());

function fakeDocument(visibilityState: string) {
  const target = new EventTarget();
  return Object.assign(target, { visibilityState });
}

function stubWebApp(version: string) {
  const handlers = new Map<string, () => void>();
  const app = {
    initData: "user=1",
    isVersionAtLeast: (wanted: string) => Number(version) >= Number(wanted),
    onEvent: vi.fn((event: string, handler: () => void) => handlers.set(event, handler)),
    offEvent: vi.fn((event: string) => handlers.delete(event)),
  };
  vi.stubGlobal("window", { Telegram: { WebApp: app } });
  return { app, handlers };
}

it("listens to the activated event when the client has it, and not to visibility", () => {
  const { app, handlers } = stubWebApp("8.0");
  const doc = fakeDocument("visible");
  vi.stubGlobal("document", doc);
  const listener = vi.fn();

  const stop = tg.onActivated(listener);
  handlers.get("activated")!();
  doc.dispatchEvent(new Event("visibilitychange"));
  expect(listener).toHaveBeenCalledTimes(1);

  stop();
  expect(app.offEvent).toHaveBeenCalledWith("activated", listener);
  expect(handlers.has("activated")).toBe(false);
});

it("falls back to the page becoming visible on older clients", () => {
  stubWebApp("7.0");
  const doc = fakeDocument("hidden");
  vi.stubGlobal("document", doc);
  const listener = vi.fn();

  const stop = tg.onActivated(listener);
  doc.dispatchEvent(new Event("visibilitychange"));
  expect(listener).not.toHaveBeenCalled();
  doc.visibilityState = "visible";
  doc.dispatchEvent(new Event("visibilitychange"));
  expect(listener).toHaveBeenCalledTimes(1);

  stop();
  doc.dispatchEvent(new Event("visibilitychange"));
  expect(listener).toHaveBeenCalledTimes(1);
});

const choice = {
  title: "Which one?",
  message: "Both work.",
  choices: [{ id: "first", text: "First" }, { id: "second", text: "Second" }],
  cancelText: "Cancel",
} as const;

it.each([["first", "first"], ["second", "second"], ["cancel", undefined], [undefined, undefined]])(
  "offers the choices in order and answers %s with %s", async (pressed, expected) => {
    const showPopup = vi.fn((_params: unknown, callback: (id?: string) => void) => callback(pressed));
    Object.assign(stubWebApp("6.2").app, { showPopup });
    expect(await tg.showChoice(choice)).toBe(expected);
    expect(showPopup.mock.calls[0]![0]).toEqual({
      title: "Which one?",
      message: "Both work.",
      buttons: [
        { id: "first", type: "default", text: "First" },
        { id: "second", type: "default", text: "Second" },
        { id: "cancel", type: "default", text: "Cancel" },
      ],
    });
  });

it.each([[true, "second"], [false, undefined]])("offers only the last choice without the popup (%s)", async (confirmed, expected) => {
  stubWebApp("6.1");
  Object.assign(window, { confirm: vi.fn(() => confirmed) });
  expect(await tg.showChoice(choice)).toBe(expected);
});
