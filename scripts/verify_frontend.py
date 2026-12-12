#!/usr/bin/env python3
"""Exercise Vite with intercepted API responses. No mock or Discord server needed."""

from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

ORIGIN = "http://127.0.0.1:5173"
API = "/HideBot/discord"
CORS = {
    "Access-Control-Allow-Origin": ORIGIN,
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type",
    "Access-Control-Expose-Headers": "Retry-After",
}


def check_width(page):
    overflow = page.locator("html, main, form, dialog[open]").evaluate_all(
        """nodes => nodes.filter(n => n.scrollWidth > n.clientWidth + 1)
                         .map(n => [n.tagName, n.clientWidth, n.scrollWidth])"""
    )
    assert not overflow, overflow


def verify(browser, mobile):
    page = browser.new_page(
        viewport={"width": 360, "height": 800} if mobile else {"width": 1280, "height": 900},
        is_mobile=mobile,
        has_touch=mobile,
        service_workers="block",
    )
    errors, external_hosts, posts = [], set(), []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.add_init_script(
        """localStorage.setItem('REACT_QUERY_OFFLINE_CACHE', '{"ip":"203.0.113.8"}');
           localStorage.setItem('unrelated', 'keep');"""
    )
    targets = [{"id": "ops", "label": "Ops channel", "default": mobile}]
    if not mobile:
        targets.insert(0, {"id": "main", "label": "Main server", "default": True})
    fail_targets = not mobile
    status = 200

    def intercept(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname not in ("127.0.0.1", "localhost"):
            external_hosts.add(url.hostname)
            return route.abort()
        if not url.path.startswith("/HideBot/"):
            if request.url.startswith(ORIGIN + "/"):
                return route.continue_()
            return route.abort()
        if request.method == "OPTIONS":
            return route.fulfill(status=204, headers=CORS)
        if url.path == API + "/targets":
            if fail_targets:
                return route.fulfill(status=503, headers=CORS, json={"error": "offline"})
            return route.fulfill(headers=CORS, json=targets)
        if url.path == API + "/version":
            return route.fulfill(headers=CORS, json="test")
        if url.path == API and request.method == "POST":
            posts.append(request.post_data_json)
            if status == 400:
                return route.fulfill(status=400, json={"code": "unknown_target"})
            if status == 503:
                return route.fulfill(status=503, body="Proxy unavailable")
            if status == 429:
                return route.fulfill(
                    status=429, headers={**CORS, "Retry-After": "3"},
                    json={"code": "rate_limited", "error": "rate limited"},
                )
            if status == 502:
                return route.fulfill(
                    status=502, headers=CORS,
                    json={"code": "delivery_unconfirmed", "error": "unknown delivery"},
                )
            return route.fulfill(
                headers=CORS,
                json={"serialNumber": 42, "historySaved": not mobile, "targetId": "ops"},
            )
        return route.fulfill(status=404, headers=CORS, json={"error": "unexpected route"})

    page.route("**/*", intercept)
    page.goto(ORIGIN)
    submit = page.locator('button[type="submit"]')
    target = page.locator('select[name="targetId"]')
    content = page.locator('textarea[name="content"]')
    dialog = page.get_by_role("dialog")
    send = dialog.get_by_role("button", name="送出", exact=True)
    if fail_targets:
        retry = page.get_by_role("button", name="重新載入")
        expect(retry).to_be_visible()
        content.fill("draft")
        expect(submit).to_be_disabled()
        fail_targets = False
        retry.click()
        expect(target).to_have_value("main")
        expect(content).to_have_value("draft")
        target.select_option("ops")
    expect(target).to_have_value("ops")
    expect(target).to_be_visible()
    assert page.evaluate("localStorage.getItem('REACT_QUERY_OFFLINE_CACHE')") is None
    assert page.evaluate("localStorage.getItem('unrelated')") == "keep"

    page.fill('input[name="username"]', "E2E Bot")
    content.fill("   ")
    if submit.is_enabled():
        submit.click()
    expect(dialog).not_to_be_visible()

    message = "晚安，今天的測試順利！"
    content.fill("x" * 200)
    submit.click()
    expect(dialog).to_contain_text("Ops channel")
    expect(dialog).to_contain_text("x" * 200)
    check_width(page)
    dialog.get_by_role("button", name="取消", exact=True).click()
    expect(content).to_have_value("x" * 200)
    assert not posts, posts
    content.fill(message)
    image = page.locator('input[name="imgUrl"]')
    image.fill("file:///bad.png")
    submit.click()
    expect(image).to_have_attribute("aria-invalid", "true")
    image.fill(ORIGIN + "/icon.png")
    submit.click()
    expect(dialog.locator('img[alt="附圖"]')).to_be_visible()
    expect(dialog.locator('img[alt="頭像"]')).to_be_visible()
    check_width(page)
    page.keyboard.press("Escape")
    image.fill("")
    check_width(page)
    variant = "mobile" if mobile else "desktop"
    page.screenshot(path=f"/tmp/hidereplier-{variant}.png", full_page=True)

    if not mobile:
        for status, notice in [(429, "3 秒"), (502, "無法確認是否已送達"), (503, "無法確認是否已送達")]:
            submit.click()
            send.click()
            expect(page.get_by_text(notice)).to_be_visible()
            expect(content).to_have_value(message)
            expect(target).to_have_value("ops")
    else:
        status = 400
        targets = [{"id": "new", "label": "New channel", "default": True}]
        submit.click()
        send.click()
        expect(target.locator('option[value="new"]')).to_have_count(1)
        expect(target).to_have_value("")
        expect(submit).to_be_disabled()
        expect(content).to_have_value(message)
        target.select_option("new")

    status = 200
    submit.click()
    expect(dialog).to_contain_text(message)
    # Two rapid activations must enqueue a single dispatch, even on a slow network.
    send.evaluate("button => { button.click(); button.click(); }")
    expect(page.get_by_text("流水號 #42")).to_be_visible()
    if mobile:
        expect(page.get_by_text("歷史紀錄未儲存")).to_be_visible()
    expect(content).to_have_value("")
    expect(page.locator('input[name="avatar_url"]')).to_have_value("")
    expected = ["ops", "new"] if mobile else ["ops"] * 4
    assert [post["targetId"] for post in posts] == expected, posts
    for post in posts:
        assert post["username"] == "E2E Bot", post
        assert post["content"] == message and "ip" not in post, post
    assert not external_hosts, external_hosts
    assert not errors, errors
    page.close()


def main():
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True)
        verify(browser, mobile=False)
        verify(browser, mobile=True)
        browser.close()


if __name__ == "__main__":
    main()
