I have run your script and can see in the db that there are many matches across the 4 match days which is good, however I can only see matches from match days 1 and 2 because of the truncation of matches when querying the endpoint, and the UI not displaying match days which it doesn't know about.

We are going to create an overhaul of the match querying system in the points-are-bad API and frontend UI.

API Querying:
* All match querying will be done using the match day as a filter
* New endpoint for querying all of the match days, which will return a list of integers
  * This will be cached in redis with a TTL of 5 mins with the key `matches_cache_all_match_days`
* New API endpoints for querying matches/predictions by match day
  * DB results will be cached in redis with key `matches_cache_matches_by_day_{match day}` for non admin requests and `matches_cache_admin_matches_by_day_{match day}` with a TTL of 5 minutes (similar for predictions)
  * Endpoints used by admin console will return flat structure
  * Endpoints used by home page/predictions page will return two parts: {"completed_matches" : list[Match], "upcoming_matches": list[Match]}, where the allocation of the matches will be done on the server side based on the current datetime

Frontend changes:
* All display filtering/truncation will be done in the UI
