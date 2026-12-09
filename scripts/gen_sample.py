#!/usr/bin/env python3
"""Generate a synthetic TikTok data export for tests, demos and screenshots.

Every name, comment and search in the output is made up. The file mirrors the
structure of a real "user_data_tiktok.json" export closely enough for the
parser, but it is not real user data.

    python3 scripts/gen_sample.py > testdata/sample_export.json
"""
import json
import random
from datetime import datetime, timedelta

rng = random.Random(42)
ME = "demo.scroller"
START = datetime(2026, 1, 1)
END = datetime(2026, 12, 6, 23, 0)

FRIENDS = ["pixel.pancake", "nightowl_nora", "bytebandit", "mochi.mood", "lofi.leo", "cactus_kid", "neon.noodle"]
SEARCHES = ["lofi study", "pasta recipe", "cat compilation", "how to fold a fitted sheet", "minecraft build ideas",
            "street food tokyo", "gym routine", "lofi study", "pasta recipe", "skate tricks", "lofi study",
            "travel hacks", "keyboard asmr", "keyboard asmr", "cat compilation", "duolingo memes"]
COMMENTS = ["this is so real 😂", "no way 😭", "the ending got me", "need part 2!!", "underrated 🔥", "who else is watching at 3am",
            "saving this", "the cat 😍", "bro really did that", "teach me pls", "okay but the music 🎶", "😂😂😂",
            "this deserves more views", "my exact morning routine honestly, coffee, panic, more coffee ☕"]
DM_LINES = ["lmao look at this", "😂😂", "send more", "omg same", "this is literally you", "bro", "wait what",
            "ok im crying", "lunch tomorrow?", "did you see the new one", "haha yes", "no way"]


def ts(t):
    return t.strftime("%Y-%m-%d %H:%M:%S")


def vid():
    return f"https://www.tiktokv.com/share/video/7{rng.randrange(10**17, 10**18)}/"


def rand_time():
    return START + timedelta(seconds=rng.randrange(int((END - START).total_seconds())))


# --- watch history: sessions weighted towards the evening ---
watch = []
day = START
while day < END:
    if rng.random() < 0.88:
        for _ in range(rng.choice([1, 2, 2, 3, 3, 4])):
            hour = rng.choices(range(24), weights=[3, 2, 1, 1, 0, 0, 1, 2, 2, 2, 2, 3, 4, 3, 3, 4, 5, 6, 7, 8, 9, 9, 7, 5])[0]
            t = day + timedelta(hours=hour, minutes=rng.randrange(60))
            for _ in range(rng.randrange(5, 45)):
                watch.append(t)
                t += timedelta(seconds=rng.randrange(6, 75))
    day += timedelta(days=1)
watch.sort(reverse=True)

likes = sorted(rng.sample(watch, len(watch) // 9), reverse=True)
favs = sorted(rng.sample(likes, len(likes) // 5), reverse=True)

chats = {}
for i, f in enumerate(FRIENDS):
    n = int(400 / (i + 1)) + rng.randrange(5)
    msgs = []
    for _ in range(n):
        t = rand_time()
        sender = ME if rng.random() < 0.45 else f
        content = vid() if rng.random() < 0.3 else rng.choice(DM_LINES)
        msgs.append({"Date": ts(t), "From": sender, "Content": content})
    msgs.sort(key=lambda m: m["Date"], reverse=True)
    chats[f"Chat History with {f}:"] = msgs

export = {
    "Comment": {"Comments": {"App": 1, "CommentsList": [
        {"date": ts(rand_time()) + " UTC", "comment": rng.choice(COMMENTS), "photo": "N/A", "video": "N/A",
         "sticker": "N/A", "originalPostUrl": "", "original post link": ""} for _ in range(140)]}},
    "Direct Message": {"Direct Messages": {"ChatHistory": chats}},
    "Likes and Favorites": {
        "Favorite Videos": {"App": 1, "FavoriteVideoList": [{"Date": ts(t), "Link": vid()} for t in favs]},
        "Favorite Sounds": {"FavoriteSoundList": [{"Date": ts(rand_time()), "Link": "https://example.invalid/sound"} for _ in range(12)]},
        "Like List": {"App": 1, "ItemFavoriteList": [{"date": ts(t), "link": vid()} for t in likes]},
    },
    "Post": {"Posts": {"VideoList": [{"Date": ts(rand_time()), "Likes": str(rng.randrange(3, 80))} for _ in range(4)]}},
    "Profile And Settings": {
        "Follower": {"App": 1, "FansList": [{"Date": ts(rand_time()), "UserName": f"fan_{i}"} for i in range(38)]},
        "Following": {"App": 1, "Following": [{"Date": ts(rand_time()), "UserName": f"creator_{i}"} for i in range(54)]},
        "Profile Info": {"App": 1, "ProfileMap": {
            "displayName": "Demo", "userName": ME, "followerCount": 212, "followingCount": 187, "likesReceived": "1043"}},
        "ProfileViews": {"ProfileViewList": [{"Date": ts(rand_time()) + " UTC", "Username": rng.choice(FRIENDS)} for _ in range(9)]},
        "Block List": {"App": 1, "BlockList": [{"Date": ts(rand_time()), "UserName": "spam_bot_9000"}]},
    },
    "TikTok Live": {"Watch Live History": {"WatchLiveMap": {
        str(7600000000000000000 + i): {"WatchTime": ts(rand_time()), "Comments": [{}] * rng.randrange(0, 3),
                                         "Questions": None, "Link": ""} for i in range(27)}}},
    "TikTok Shop": {
        "Order History": {"OrderHistories": {
            "1001": {"order_date": ts(rand_time()), "total_price": "12.99 EUR"},
            "1002": {"order_date": ts(rand_time()), "total_price": "7.50 EUR"}}},
        "Product Browsing History": {"ProductBrowsingHistories": [{"browsing_date": ts(rand_time()), "shop_name": "Demo Shop",
                                                                   "product_name": "Desk lamp"} for _ in range(18)]},
    },
    "Your Activity": {
        "Activity Summary": {"ActivitySummaryMap": {
            "videosCommentedOnSinceAccountRegistration": 610, "videosSharedSinceAccountRegistration": 980,
            "videosWatchedToTheEndSinceAccountRegistration": 48210}},
        "Ads Visit History": {"AdsVisitHistoryList": [{"CreateTime": ts(rand_time()), "AdTitle": rng.choice(["Cozy Sneakers", "Language App", "Puzzle Game"]),
                                                       "AdLink": "https://example.invalid/ad"} for _ in range(21)]},
        "Login History": {"LoginHistoryList": [{"Date": ts(rand_time()), "DeviceModel": rng.choice(["iPhone16,2", "iPhone16,2", "iPad14,1"])} for _ in range(400)]},
        "Purchases": {"SendGifts": {"SendGifts": [{"Date": ts(rand_time()), "GiftAmount": "1", "UserName": "lofi.leo"} for _ in range(5)]}},
        "Reposts": {"RepostList": [{"Date": ts(t), "Link": vid()} for t in rng.sample(watch, 160)]},
        "Searches": {"SearchList": sorted([{"Date": ts(rand_time()), "SearchTerm": rng.choice(SEARCHES)} for _ in range(230)],
                                          key=lambda s: s["Date"], reverse=True)},
        "Share History": {"ShareHistoryList": [{"Date": ts(t), "SharedContent": "share_video", "Link": vid(),
                                                "Method": rng.choices(["chat_head", "copy", "whatsapp", "instagram"], weights=[10, 3, 2, 1])[0]}
                                               for t in rng.sample(watch, 420)]},
        "Watch History": {"VideoList": [{"Date": ts(t), "Link": vid()} for t in watch]},
    },
}
json.dump(export, __import__("sys").stdout, ensure_ascii=False)
