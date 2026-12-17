"""Exercise the built SPA with Chromium and deterministic exchange rates.

Usage: python tests/verification/browser_smoke.py URL SCREENSHOT_DIRECTORY
Install Playwright and Chromium separately; neither is an app dependency.
"""
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

base, output = sys.argv[1:]
output = Path(output)
output.mkdir(parents=True, exist_ok=True)

with sync_playwright() as p:
    browser = p.chromium.launch()
    try:
        for width, text_size in ((320, 100), (768, 100), (1280, 100), (390, 200)):
            for scheme in ("light", "dark"):
                context = browser.new_context(viewport={"width": width, "height": 900}, color_scheme=scheme)
                page = context.new_page()
                errors = []
                page.on("pageerror", lambda error: errors.append(str(error)))

                def tab(name):
                    return page.get_by_role("tab", name=name, exact=True)

                def capture(mode):
                    suffix = f"-text-{text_size}" if text_size != 100 else ""
                    page.screenshot(path=str(output / f"{width}-{scheme}-{mode}{suffix}.png"), full_page=True)
                    if not page.evaluate("document.documentElement.scrollWidth <= window.innerWidth"):
                        overflow = page.evaluate("""() => ({
                            viewport: window.innerWidth,
                            document: document.documentElement.scrollWidth,
                            elements: Array.from(document.querySelectorAll('body *'))
                                .filter(element => {
                                    const rect = element.getBoundingClientRect();
                                    return rect.width > 0 && (rect.right > window.innerWidth || rect.left < 0);
                                })
                                .slice(0, 30)
                                .map(element => {
                                    const rect = element.getBoundingClientRect();
                                    return {
                                        tag: element.tagName,
                                        id: element.id,
                                        className: element.getAttribute('class'),
                                        left: rect.left,
                                        right: rect.right,
                                        width: rect.width,
                                        scrollWidth: element.scrollWidth,
                                        clientWidth: element.clientWidth
                                    };
                                })
                        })""")
                        print(f"OVERFLOW {width}px {scheme} {mode}: {overflow}", flush=True)
                    assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), (width, scheme, mode)

                page.goto(base)
                if text_size != 100:
                    original_size = page.evaluate("parseFloat(getComputedStyle(document.documentElement).fontSize)")
                    page.evaluate("(size) => { document.documentElement.style.fontSize = size + '%' }", text_size)
                    assert page.evaluate("parseFloat(getComputedStyle(document.documentElement).fontSize)") == original_size * 2
                expect(page.get_by_role("tab")).to_have_text(["Simple", "Scientific", "Currency"])
                assert page.get_by_role("tab").evaluate_all("""tabs => tabs.every(tab => {
                    const panel = document.getElementById(tab.getAttribute('aria-controls'));
                    return panel && panel.getAttribute('aria-labelledby') === tab.id
                        && panel.hidden === (tab.getAttribute('aria-selected') !== 'true');
                })""")
                assert page.get_by_role("tab").evaluate_all(
                    "tabs => tabs.every(tab => tab.scrollWidth <= tab.clientWidth && tab.scrollHeight <= tab.clientHeight + 1)"
                )
                keys = page.get_by_role("group", name="Simple calculator keys")
                expect(keys).to_be_visible()
                display = page.get_by_role("status", name="Simple calculator display")
                for key in ("1", "divide", "3", "multiply", "3", "equals"):
                    keys.get_by_role("button", name=key, exact=True).click()
                expect(display).to_have_text("1")
                expect(display).to_have_attribute("aria-busy", "false")
                expect(keys.get_by_role("button", name="CE clear entry", exact=True)).to_have_text("CE")
                expect(keys.get_by_role("button", name="1/x reciprocal", exact=True)).to_have_text("1/x")
                keys.get_by_role("button", name="C clear all", exact=True).click()
                if text_size == 200:
                    for digit in "1234567890123456":
                        keys.get_by_role("button", name=digit, exact=True).click()
                    expect(display).to_have_text("1234567890123456")
                    primary = display.locator("[data-size]")
                    assert primary.evaluate("el => el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight + 1")
                    assert display.evaluate("el => el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight + 1")
                    capture("simple-long")
                    keys.get_by_role("button", name="C clear all", exact=True).click()
                keys.get_by_role("button", name="7", exact=True).click()
                capture("simple")
                tab("Simple").focus()
                page.keyboard.press("ArrowRight")
                expect(tab("Scientific")).to_be_focused()
                field = page.get_by_role("textbox", name="Expression")
                expect(field).to_be_visible()
                expect(page.get_by_role("button", name="ln natural logarithm", exact=True)).to_have_text("ln")
                more = page.get_by_role("button", name="More functions", exact=True)
                if more.is_visible():
                    more.click()
                    expect(page.get_by_role("button", name="sinh hyperbolic sine", exact=True)).to_be_visible()
                    expect(page.get_by_role("button", name="log₂ logarithm base 2", exact=True)).to_be_visible()
                    back = page.get_by_role("button", name="Back to main functions", exact=True)
                    expect(back).to_have_text("Back")
                    back.click()
                field.fill("1/3")
                field.press("Enter")
                result = page.get_by_role("group", name="Result", exact=True)
                expect(result).to_contain_text("0.333333333333333")
                field.fill("ans*3")
                field.press("Enter")
                expect(result).to_have_text("1")
                capture("scientific")
                tab("Scientific").focus()
                page.keyboard.press("ArrowRight")
                expect(tab("Currency")).to_be_focused()
                amount = page.get_by_role("textbox", name="Amount")
                source = page.get_by_role("combobox", name="From")
                target = page.get_by_role("combobox", name="To")
                expect(source).to_be_enabled()
                source.select_option("USD")
                target.select_option("EUR")
                amount.fill("250")
                amount.press("Enter")
                panel = page.get_by_role("group", name="Converted amount")
                expect(panel).to_contain_text("233.56 EUR")
                expect(panel).to_have_attribute("aria-busy", "false")
                amount.fill("250 ")
                expect(panel).to_have_attribute("aria-busy", "false")
                expect(panel).to_contain_text("233.56 EUR")
                capture("currency")
                if text_size == 200:
                    # Hold a real conversion request to inspect the updating state.
                    held = []
                    pattern = "**/api/v1/convert"
                    page.route(pattern, lambda route: held.append(route))
                    amount.fill("251")
                    amount.press("Enter")
                    expect(panel).to_have_attribute("aria-busy", "true")
                    expect(panel).to_contain_text("Updating. Showing the previous result")
                    expect(panel).to_contain_text("233.56 EUR")
                    ratios = panel.evaluate(r"""panel => {
                        const luminance = value => {
                            const rgb = value.match(/\\d+(?:\\.\\d+)?/g).slice(0, 3)
                                .map(Number).map(c => c / 255)
                                .map(c => c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
                            return rgb[0] * 0.2126 + rgb[1] * 0.7152 + rgb[2] * 0.0722;
                        };
                        const bg = luminance(getComputedStyle(panel).backgroundColor);
                        return Array.from(panel.children).map(el => {
                            const style = getComputedStyle(el);
                            const fg = luminance(style.color);
                            return { opacity: Number(style.opacity), contrast: (Math.max(fg, bg) + 0.05) / (Math.min(fg, bg) + 0.05) };
                        });
                    }""")
                    assert all(item["opacity"] == 1 and item["contrast"] >= 4.5 for item in ratios), ratios
                    capture("currency-updating")
                    # A Playwright event may still be queued while the UI is already busy.
                    for _ in range(50):
                        if held:
                            break
                        page.wait_for_timeout(20)
                    assert len(held) == 1, len(held)
                    held[0].continue_()
                    page.unroute(pattern)
                    expect(panel).to_have_attribute("aria-busy", "false")
                    print(f"PASS {width}px {scheme} {text_size}% text: uncut display, tab targets, updating contrast {ratios}", flush=True)
                amount.fill("-1")
                expect(page.get_by_role("alert")).to_be_visible()
                amount.fill("250")
                amount.press("Enter")
                expect(panel).to_contain_text("233.56 EUR")
                tab("Simple").click()
                expect(display).to_have_text("7")
                tab("Scientific").click()
                expect(field).to_have_value("ans*3")
                tab("Currency").click()
                expect(amount).to_have_value("250")
                expect(panel).to_contain_text("233.56 EUR")
                assert not errors, errors
                print(f"PASS {width}px {scheme} {text_size}% text: tabs, exact chaining, conversion, validation, state preservation, no horizontal overflow")
                context.close()
    finally:
        browser.close()
