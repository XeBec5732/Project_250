#!/bin/bash
# End-to-end API test against a running server. Usage: api_test.sh http://localhost:8099
# Requires: curl, python3. Set ADMIN_PASSWORD to the admin password in your .env.
ADMIN_PASSWORD=${ADMIN_PASSWORD:-ChangeMe123}
RUN=$RANDOM; B=${1:-http://localhost:8080}; J=/tmp/jar; rm -f $J; PASS=0; FAIL=0
H='-H X-Requested-With:fetch -H Content-Type:application/json'
check(){ if [ "$2" == "$3" ]; then PASS=$((PASS+1)); echo "PASS $1"; else FAIL=$((FAIL+1)); echo "FAIL $1 (expected $3 got $2)"; fi; }
code(){ curl -s -o /tmp/body -w "%{http_code}" "$@"; }
check "health" $(code $B/api/health) 200
check "admin w/o login → 401" $(code $B/api/admin/dashboard) 401
check "bad login → 401" $(code -c $J $H -XPOST $B/api/admin/login -d '{"username":"admin","password":"wrong"}') 401
check "login" $(code -c $J $H -XPOST $B/api/admin/login -d '{"username":"admin","password":"'"$ADMIN_PASSWORD"'"}') 200
grep -q HttpOnly $J && check "cookie HttpOnly" 1 1 || check "cookie HttpOnly" 0 1
check "me" $(code -b $J $B/api/admin/me) 200
check "dashboard" $(code -b $J $B/api/admin/dashboard) 200
check "CSRF header required" $(code -b $J -XPOST -H Content-Type:application/json $B/api/admin/teachers -d '{}') 403
check "teacher validation 422" $(code -b $J $H -XPOST $B/api/admin/teachers -d '{"full_name":""}') 422
check "create teacher" $(code -b $J $H -XPOST $B/api/admin/teachers -d '{"full_name":"Test Teacher","designation":"Assistant Teacher","subject":"Testing","joined_year":"2020","is_active":true}') 201
TID=$(python3 -c "import json;print(json.load(open('/tmp/body'))['id'])")
check "public sees teacher" $(curl -s "$B/api/teachers?q=Test%20Teacher" | python3 -c "import json,sys;print(json.load(sys.stdin)['total'])") 1
check "update teacher" $(code -b $J $H -XPUT $B/api/admin/teachers/$TID -d '{"full_name":"Test Teacher 2","designation":"Senior Teacher","is_active":false}') 200
check "inactive hidden from public" $(code $B/api/teachers/$TID) 404
check "SQLi-ish search harmless" $(code "$B/api/teachers?q=%27%3B%20DROP%20TABLE%20teachers%3B--") 200
check "unknown enum filter 400" $(code "$B/api/activities?category=hack") 400
check "delete teacher" $(code -b $J $H -XDELETE $B/api/admin/teachers/$TID) 204
check "delete again 404" $(code -b $J $H -XDELETE $B/api/admin/teachers/$TID) 404
check "gallery two parents 422" $(code -b $J $H -XPOST $B/api/admin/gallery -d '{"image_url":"/x.png","category":"event","activity_id":1,"sports_event_id":1}') 422
check "bad FK 400" $(code -b $J $H -XPOST $B/api/admin/achievements -d '{"title":"x","category":"sports","sports_event_id":99999}') 400
check "javascript: url rejected" $(code -b $J $H -XPOST $B/api/admin/facilities -d '{"title":"X","image_url":"javascript:alert(1)"}') 422
# notices
FUT=$(date -d '+2 days' +%Y-%m-%dT%H:%M)
check "create scheduled notice" $(code -b $J $H -XPOST $B/api/admin/notices -d "{\"title\":\"Future\",\"category\":\"general\",\"publish_at\":\"$FUT\"}") 201
NID=$(python3 -c "import json;print(json.load(open('/tmp/body'))['id'])")
check "scheduled hidden publicly" $(code $B/api/notices/$NID) 404
check "publish now" $(code -b $J $H -XPUT $B/api/admin/notices/$NID -d '{"title":"Now","category":"general","publish_at":""}') 200
check "now public" $(code $B/api/notices/$NID) 200
check "pin" $(code -b $J $H -XPATCH $B/api/admin/notices/$NID/pin -d '{"is_pinned":true}') 200
check "pinned first" $(curl -s "$B/api/notices?limit=1" | python3 -c "import json,sys;print(json.load(sys.stdin)['items'][0]['id'])") $NID
check "filter category" $(curl -s "$B/api/notices?category=holidays" | python3 -c "import json,sys;d=json.load(sys.stdin);print(all(n['category']=='holidays' for n in d['items']) and d['total']>0)") True
check "delete notice" $(code -b $J $H -XDELETE $B/api/admin/notices/$NID) 204
# uploads
printf '\x89PNG\r\n\x1a\n0000000000000000' > /tmp/t.png; echo '<svg onload=alert(1)>' > /tmp/t.svg; printf '%%PDF-1.4\n%%test\n' > /tmp/t.pdf
check "upload png" $(code -b $J -H X-Requested-With:fetch -F file=@/tmp/t.png -F kind=image $B/api/admin/uploads) 201
URL=$(python3 -c "import json;print(json.load(open('/tmp/body'))['url'])")
check "uploaded file served" $(code $B$URL) 200
check "svg upload rejected" $(code -b $J -H X-Requested-With:fetch -F file=@/tmp/t.svg $B/api/admin/uploads) 415
check "pdf as image rejected" $(code -b $J -H X-Requested-With:fetch -F file=@/tmp/t.pdf -F kind=image $B/api/admin/uploads) 415
check "upload pdf" $(code -b $J -H X-Requested-With:fetch -F file=@/tmp/t.pdf -F kind=pdf $B/api/admin/uploads) 201
check "upload dir listing blocked" $(code $B/uploads/) 404
# admissions
check "admission validation 422" $(code -XPOST -H Content-Type:application/json $B/api/admissions -d '{"applicant_name":"A","guardian_phone":"123"}') 422
check "admission submit" $(code -XPOST -H Content-Type:application/json $B/api/admissions -d '{"applicant_name":"Rahim Uddin","class_applying":"Class 6","guardian_name":"Karim Uddin","guardian_phone":"01712-345678","email":"k@example.com"}') 201
grep -q '"reference_no":"SJ-' /tmp/body && check "reference no" 1 1 || check "reference no" 0 1
AID=$(curl -s -b $J "$B/api/admin/admissions?status=pending" | python3 -c "import json,sys;print(json.load(sys.stdin)['items'][0]['id'])")
check "status update" $(code -b $J $H -XPATCH $B/api/admin/admissions/$AID -d '{"status":"accepted","admin_note":"ok"}') 200
grep -q '"reviewed_by_name":"Site Administrator"' /tmp/body && check "reviewer recorded" 1 1 || check "reviewer recorded" 0 1
check "bad status 422" $(code -b $J $H -XPATCH $B/api/admin/admissions/$AID -d '{"status":"maybe"}') 422
# school
check "school update validation" $(code -b $J $H -XPUT $B/api/admin/school -d '{"name":""}') 422
SCH=$(curl -s $B/api/school | python3 -c "import json,sys;d=json.load(sys.stdin);d['motto']='Test motto';print(json.dumps(d))")
check "school update" $(code -b $J $H -XPUT $B/api/admin/school -d "$SCH") 200
check "motto saved" "$(curl -s $B/api/school | python3 -c "import json,sys;print(json.load(sys.stdin)['motto'])")" "Test motto"
# roles
check "create editor" $(code -b $J $H -XPOST $B/api/admin/admins -d "{\"username\":\"editor$RUN\",\"full_name\":\"Ed\",\"password\":\"EditorPass1\",\"role\":\"editor\"}") 201
EJ=/tmp/jar2; curl -s -c $EJ $H -XPOST $B/api/admin/login -d "{\"username\":\"editor$RUN\",\"password\":\"EditorPass1\"}" >/dev/null
check "editor can edit content" $(code -b $EJ $B/api/admin/teachers) 200
check "editor cannot list admins" $(code -b $EJ $B/api/admin/admins) 403
check "editor cannot delete application" $(code -b $EJ $H -XDELETE $B/api/admin/admissions/$AID) 403
check "superadmin deletes application" $(code -b $J $H -XDELETE $B/api/admin/admissions/$AID) 204
check "cannot delete self" $(code -b $J $H -XDELETE $B/api/admin/admins/1) 400
# visitors
VJ=/tmp/jar3; rm -f $VJ
T1=$(curl -s -c $VJ -b $VJ -XPOST $B/api/visitors/track | python3 -c "import json,sys;print(json.load(sys.stdin)['total_visits'])")
T2=$(curl -s -c $VJ -b $VJ -XPOST $B/api/visitors/track | python3 -c "import json,sys;print(json.load(sys.stdin)['total_visits'])")
check "refresh not counted" $T2 $T1
T3=$(curl -s -XPOST $B/api/visitors/track | python3 -c "import json,sys;print(json.load(sys.stdin)['total_visits'])")
check "new session counted" $T3 $((T1+1))
# ---------- student & teacher portals ----------
SJ=/tmp/jar_s; TJ=/tmp/jar_t; rm -f $SJ $TJ
check "student bad login" $(code -c $SJ $H -XPOST $B/api/student/login -d '{"student_code":"S202607A05","password":"nope"}') 401
check "student login" $(code -c $SJ $H -XPOST $B/api/student/login -d '{"student_code":"s202607a05","password":"student123"}') 200
check "student me" $(code -b $SJ $B/api/student/me) 200
check "student sees 3 published exams" $(curl -s -b $SJ $B/api/student/results | python3 -c "import json,sys;print(len(json.load(sys.stdin)['items']))") 3
check "student cannot use teacher API" $(code -b $SJ $B/api/teacher/students) 401
check "student cannot use admin API" $(code -b $SJ $B/api/admin/dashboard) 401
check "teacher login" $(code -c $TJ $H -XPOST $B/api/teacher/login -d '{"username":"teacher1","password":"teacher123"}') 200
check "teacher cannot use admin API" $(code -b $TJ $B/api/admin/teachers) 401
check "students per class = 20" $(curl -s -b $TJ "$B/api/teacher/students?class=9" | python3 -c "import json,sys;print(json.load(sys.stdin)['total'])") 20
check "total students = 160" $(curl -s -b $TJ "$B/api/teacher/students?limit=1" | python3 -c "import json,sys;print(json.load(sys.stdin)['total'])") 160
check "student validation 422" $(code -b $TJ $H -XPOST $B/api/teacher/students -d '{"full_name":"X","class_level":99,"section":"Z","roll":0,"blood_group":"Q"}') 422
check "create student" $(code -b $TJ $H -XPOST $B/api/teacher/students -d "{\"full_name\":\"Test Student $RUN\",\"class_level\":5,\"section\":\"C\",\"roll\":$((RUN%200+1)),\"blood_group\":\"O+\",\"father_name\":\"F\",\"mother_name\":\"M\",\"address\":\"Khulna\",\"password\":\"Student999\"}") 201
NSID=$(python3 -c "import json;print(json.load(open('/tmp/body'))['id'])"); NCODE=$(python3 -c "import json;print(json.load(open('/tmp/body'))['student_code'])")
check "duplicate roll 422" $(code -b $TJ $H -XPOST $B/api/teacher/students -d "{\"full_name\":\"Dup Student\",\"class_level\":5,\"section\":\"C\",\"roll\":$((RUN%200+1))}") 422
EXAM=$(curl -s -b $TJ $B/api/teacher/meta | python3 -c "import json,sys;print([e['id'] for e in json.load(sys.stdin)['exams'] if not e['is_published']][0])")
SUBJ=$(curl -s -b $TJ $B/api/teacher/meta | python3 -c "import json,sys;print(json.load(sys.stdin)['subjects_by_class']['5'][0]['id'])")
check "marks over full 422" $(code -b $TJ $H -XPUT $B/api/teacher/results -d "{\"exam_id\":$EXAM,\"entries\":[{\"student_id\":$NSID,\"subject_id\":$SUBJ,\"marks\":150}]}") 422
check "save marks" $(code -b $TJ $H -XPUT $B/api/teacher/results -d "{\"exam_id\":$EXAM,\"entries\":[{\"student_id\":$NSID,\"subject_id\":$SUBJ,\"marks\":85}]}") 200
printf "student_code,subject_code,marks\n$NCODE,ENG,72\n$NCODE,MATH,91\n" > /tmp/marks.csv
check "CSV import" $(code -b $TJ -H X-Requested-With:fetch -F file=@/tmp/marks.csv -F exam_id=$EXAM $B/api/teacher/results/import) 200
grep -q '"saved":2' /tmp/body && check "CSV saved 2 rows" 1 1 || check "CSV saved 2 rows" 0 1
printf "student_code,subject_code,marks\nNOPE,ENG,72\n" > /tmp/bad.csv
check "CSV unknown student 422" $(code -b $TJ -H X-Requested-With:fetch -F file=@/tmp/bad.csv -F exam_id=$EXAM $B/api/teacher/results/import) 422
check "CSV template" $(code -b $TJ "$B/api/teacher/results/template?exam_id=$EXAM&class=5&section=C") 200
NJ=/tmp/jar_n; curl -s -c $NJ $H -XPOST $B/api/student/login -d "{\"student_code\":\"$NCODE\",\"password\":\"Student999\"}" >/dev/null
check "unpublished hidden from student" $(curl -s -b $NJ $B/api/student/results | python3 -c "import json,sys;print(len(json.load(sys.stdin)['items']))") 0
check "publish exam" $(code -b $TJ $H -XPATCH $B/api/teacher/exams/$EXAM -d '{"is_published":true}') 200
check "now visible to student" $(curl -s -b $NJ $B/api/student/results | python3 -c "import json,sys;d=json.load(sys.stdin)['items'];print(len(d[0]['subjects']))") 3
check "unpublish exam" $(code -b $TJ $H -XPATCH $B/api/teacher/exams/$EXAM -d '{"is_published":false}') 200
check "add achievement" $(code -b $TJ $H -XPOST $B/api/teacher/achievements -d "{\"student_id\":$NSID,\"title\":\"Test award\",\"category\":\"academic\",\"year\":2026}") 201
check "delete student" $(code -b $TJ $H -XDELETE $B/api/teacher/students/$NSID) 204
check "deleted student's session gone" $(code -b $NJ $B/api/student/me) 401
check "public stats" $(code $B/api/stats) 200
grep -q '"guardian_phone"' /tmp/body && check "stats has no personal data" 0 1 || check "stats has no personal data" 1 1
check "public alumni" $(code $B/api/alumni) 200
check "admin lists teacher logins" $(code -b $J $B/api/admin/teacher-accounts) 200
check "teacher logout" $(code -b $TJ $H -XPOST $B/api/teacher/logout) 200
check "teacher session revoked" $(code -b $TJ $B/api/teacher/me) 401
check "logout" $(code -b $J -c $J $H -XPOST $B/api/admin/logout) 200
check "session revoked" $(code -b $J $B/api/admin/me) 401
check "unknown api JSON 404" $(code $B/api/nothing) 404
echo "RESULT: $PASS passed, $FAIL failed"
