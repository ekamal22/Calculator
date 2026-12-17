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
        for width in (320, 768, 1280):
            for scheme in ("light", "dark"):
                context = browser.new_context(viewport={"width": width, "height": 900}, color_scheme=scheme)
                page = context.new_page()
                errors = []
                page.on("pageerror", lambda error: errors.append(str(error)))

                def tab(name):
                    return page.get_by_role("tab", name=name, exact=True)

                def capture(mode):
                    page.screenshot(path=str(output / f"{width}-{scheme}-{mode}.png"), full_page=True)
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
                expect(page.get_by_role("tab")).to_have_text(["Simple", "Scientific", "Currency"])
                keys = page.get_by_role("group", name="Simple calculator keys")
                expect(keys).to_be_visible()
                display = page.get_by_role("status", name="Simple calculator display")
                for key in ("1", "divide", "3", "multiply", "3", "equals"):
                    keys.get_by_role("button", name=key, exact=True).click()
                expect(display).to_have_text("1")
                expect(display).to_have_attribute("aria-busy", "false")
                keys.get_by_role("button", name="clear all", exact=True).click()
                keys.get_by_role("button", name="7", exact=True).click()
                capture("simple")
                tab("Simple").focus()
                page.keyboard.press("ArrowRight")
                expect(tab("Scientific")).to_be_focused()
                field = page.get_by_role("textbox", name="Expression")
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
                print(f"PASS {width}px {scheme}: tabs, exact chaining, conversion, validation, state preservation, no horizontal overflow")
                context.close()
    finally:
        browser.close()
