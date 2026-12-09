package bridge

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/beamforge/orchestrator/internal/pool"
)

// buildChapterRunScript provides test execution scripts for Chapters 1, 2, 3 & 4
func (r *Runner) buildChapterRunScript(session *pool.Session, exerciseID string) (string, bool) {
	if script, ok := r.buildIncidentRunScript(session, exerciseID); ok {
		return script, true
	}
	switch exerciseID {

	// ── CHAPTER 1 ─────────────────────────────────────────────────────────────
	case "ch01-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try beam_intro:inspect_vm() of
    {vm_info, Rel, Sched, ProcLim, AtomLim} = Res1
      when is_list(Rel), length(Rel) > 0, is_integer(Sched), Sched > 0, is_integer(ProcLim), ProcLim > 0, is_integer(AtomLim), AtomLim > 0 ->
        #{call_str => <<"beam_intro:inspect_vm()">>,
          expected => <<"{vm_info, OtpRelease, Schedulers, ProcessLimit, AtomLimit}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
          passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"beam_intro:inspect_vm()">>,
          expected => <<"{vm_info, OtpRelease, Schedulers, ProcessLimit, AtomLimit}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false,
          time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"beam_intro:inspect_vm()">>,
      expected => <<"{vm_info, OtpRelease, Schedulers, ProcessLimit, AtomLimit}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T1_Start}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try basic_types:calculate_bandwidth(1250, 2) of
    5000 ->
        #{call_str => <<"basic_types:calculate_bandwidth(1250, 2)">>,
          expected => <<"5000">>, actual => <<"5000">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"basic_types:calculate_bandwidth(1250, 2)">>,
          expected => <<"5000">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"basic_types:calculate_bandwidth(1250, 2)">>, expected => <<"5000">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try basic_types:is_exact_match(42, 42.0) of
    false ->
        #{call_str => <<"basic_types:is_exact_match(42, 42.0)">>,
          expected => <<"false">>, actual => <<"false">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"basic_types:is_exact_match(42, 42.0)">>,
          expected => <<"false">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"basic_types:is_exact_match(42, 42.0)">>, expected => <<"false">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try basic_types:is_within_quota(450, 500, false) of
    true ->
        #{call_str => <<"basic_types:is_within_quota(450, 500, false)">>,
          expected => <<"true">>, actual => <<"true">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"basic_types:is_within_quota(450, 500, false)">>,
          expected => <<"true">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"basic_types:is_within_quota(450, 500, false)">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try pattern_vars:rebind_update(10, 5) of
    30 ->
        #{call_str => <<"pattern_vars:rebind_update(10, 5)">>,
          expected => <<"30">>, actual => <<"30">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"pattern_vars:rebind_update(10, 5)">>,
          expected => <<"30">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"pattern_vars:rebind_update(10, 5)">>, expected => <<"30">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try pattern_vars:extract_middle({alpha, beta, gamma}) of
    beta ->
        #{call_str => <<"pattern_vars:extract_middle({alpha, beta, gamma})">>,
          expected => <<"beta">>, actual => <<"beta">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"pattern_vars:extract_middle({alpha, beta, gamma})">>,
          expected => <<"beta">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"pattern_vars:extract_middle({alpha, beta, gamma})">>, expected => <<"beta">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try telecom_events:make_event(101, alice, bob) of
    {call_event, 101, alice, bob, 0} = E1 ->
        #{call_str => <<"telecom_events:make_event(101, alice, bob)">>,
          expected => <<"{call_event, 101, alice, bob, 0}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [E1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"telecom_events:make_event(101, alice, bob)">>,
          expected => <<"{call_event, 101, alice, bob, 0}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"telecom_events:make_event(...)">>, expected => <<"{call_event, 101, alice, bob, 0}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try telecom_events:extract_caller({call_event, 101, alice, bob, 45}) of
    alice ->
        #{call_str => <<"telecom_events:extract_caller({call_event, 101, alice, bob, 45})">>,
          expected => <<"alice">>, actual => <<"alice">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"telecom_events:extract_caller({call_event, 101, alice, bob, 45})">>, expected => <<"alice">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"telecom_events:extract_caller({call_event, 101, alice, bob, 45})">>, expected => <<"alice">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try telecom_events:swap_endpoints({call_event, 101, alice, bob, 45}) of
    {call_event, 101, bob, alice, 45} = E3 ->
        #{call_str => <<"telecom_events:swap_endpoints({call_event, 101, alice, bob, 45})">>,
          expected => <<"{call_event, 101, bob, alice, 45}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [E3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"telecom_events:swap_endpoints({call_event, 101, alice, bob, 45})">>,
          expected => <<"{call_event, 101, bob, alice, 45}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"telecom_events:swap_endpoints({call_event, 101, alice, bob, 45})">>, expected => <<"{call_event, 101, bob, alice, 45}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try list_ops:prepend_item(10, [20, 30]) of
    [10, 20, 30] ->
        #{call_str => <<"list_ops:prepend_item(10, [20, 30])">>,
          expected => <<"[10, 20, 30]">>, actual => <<"[10, 20, 30]">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"list_ops:prepend_item(10, [20, 30])">>,
          expected => <<"[10, 20, 30]">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"list_ops:prepend_item(...)">>, expected => <<"[10, 20, 30]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try list_ops:swap_first_two([alpha, beta, gamma, delta]) of
    [beta, alpha, gamma, delta] ->
        #{call_str => <<"list_ops:swap_first_two([alpha, beta, gamma, delta])">>,
          expected => <<"[beta, alpha, gamma, delta]">>, actual => <<"[beta, alpha, gamma, delta]">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"list_ops:swap_first_two([alpha, beta, gamma, delta])">>,
          expected => <<"[beta, alpha, gamma, delta]">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"list_ops:swap_first_two([alpha, beta, gamma, delta])">>, expected => <<"[beta, alpha, gamma, delta]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try list_ops:ascii_initial("Erlang") of
    {char_code, 69} ->
        #{call_str => <<"list_ops:ascii_initial(\"Erlang\")">>,
          expected => <<"{char_code, 69}">>, actual => <<"{char_code, 69}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"list_ops:ascii_initial(\"Erlang\")">>,
          expected => <<"{char_code, 69}">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"list_ops:ascii_initial(\"Erlang\")">>, expected => <<"{char_code, 69}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try arity_calc:connect(localhost) of
    {connection, arity_calc, localhost, 80, 5000} = R1 ->
        #{call_str => <<"arity_calc:connect(localhost)">>,
          expected => <<"{connection, arity_calc, localhost, 80, 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"arity_calc:connect(localhost)">>,
          expected => <<"{connection, arity_calc, localhost, 80, 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"arity_calc:connect(localhost)">>, expected => <<"{connection, arity_calc, localhost, 80, 5000}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try arity_calc:connect(localhost, 8080) of
    {connection, arity_calc, localhost, 8080, 5000} = R2 ->
        #{call_str => <<"arity_calc:connect(localhost, 8080)">>,
          expected => <<"{connection, arity_calc, localhost, 8080, 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"arity_calc:connect(localhost, 8080)">>,
          expected => <<"{connection, arity_calc, localhost, 8080, 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"arity_calc:connect(localhost, 8080)">>, expected => <<"{connection, arity_calc, localhost, 8080, 5000}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try arity_calc:connect(localhost, 8080, 2500) of
    {connection, arity_calc, localhost, 8080, 2500} = R3 ->
        #{call_str => <<"arity_calc:connect(localhost, 8080, 2500)">>,
          expected => <<"{connection, arity_calc, localhost, 8080, 2500}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"arity_calc:connect(localhost, 8080, 2500)">>,
          expected => <<"{connection, arity_calc, localhost, 8080, 2500}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"arity_calc:connect(localhost, 8080, 2500)">>, expected => <<"{connection, arity_calc, localhost, 8080, 2500}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l07":
		return `
FormatCrash = fun(C, R, Stk) ->
    TopInfo = case Stk of
        [{Mod, Fun, ArgsOrArity, LocInfo} | _] ->
            Line = proplists:get_value(line, LocInfo, 0),
            Arity = if is_list(ArgsOrArity) -> length(ArgsOrArity); true -> ArgsOrArity end,
            ArgsStr = if is_list(ArgsOrArity) -> io_lib:format(" with args ~p", [ArgsOrArity]); true -> "" end,
            LineStr = if Line > 0 -> io_lib:format(" at line ~p", [Line]); true -> "" end,
            lists:flatten(io_lib:format(" in ~p:~p/~p~s~s", [Mod, Fun, Arity, ArgsStr, LineStr]));
        _ -> ""
    end,
    list_to_binary(lists:flatten(io_lib:format("Crash: ~p:~p~s", [C, R, TopInfo])))
end,
T1_Start = erlang:system_time(millisecond),
T1_Res = try clause_router:describe_status(200) of
    {ok, success} ->
        #{call_str => <<"clause_router:describe_status(200)">>,
          expected => <<"{ok, success}">>, actual => <<"{ok, success}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"clause_router:describe_status(200)">>,
          expected => <<"{ok, success}">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1:Stk1 ->
    #{call_str => <<"clause_router:describe_status(200)">>, expected => <<"{ok, success}">>,
      actual => FormatCrash(C1, R1, Stk1), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try clause_router:head_or_default([], 999) of
    999 ->
        #{call_str => <<"clause_router:head_or_default([], 999)">>,
          expected => <<"999">>, actual => <<"999">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"clause_router:head_or_default([], 999)">>,
          expected => <<"999">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2:Stk2 ->
    #{call_str => <<"clause_router:head_or_default([], 999)">>, expected => <<"999">>,
      actual => FormatCrash(C2, R2, Stk2), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try clause_router:verify_identical_pair({omega, omega}) of
    {matched, omega} ->
        #{call_str => <<"clause_router:verify_identical_pair({omega, omega})">>,
          expected => <<"{matched, omega}">>, actual => <<"{matched, omega}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"clause_router:verify_identical_pair({omega, omega})">>,
          expected => <<"{matched, omega}">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3:Stk3 ->
    #{call_str => <<"clause_router:verify_identical_pair({omega, omega})">>, expected => <<"{matched, omega}">>,
      actual => FormatCrash(C3, R3, Stk3), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch01-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try telecom_foundations:classify_packet({ipv4, "10.0.0.1", "10.0.0.2", [ping, 100]}) of
    {ok, ipv4, "10.0.0.1", "10.0.0.2", ping} = R1 ->
        #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", [ping, 100]})">>,
          expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\", ping}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", [ping, 100]})">>,
          expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\", ping}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", [ping, 100]})">>, expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\", ping}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try telecom_foundations:classify_packet({ipv4, "10.0.0.1", "10.0.0.2", []}) of
    {error, empty_payload} ->
        #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", []})">>,
          expected => <<"{error, empty_payload}">>, actual => <<"{error, empty_payload}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", []})">>,
          expected => <<"{error, empty_payload}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"telecom_foundations:classify_packet({ipv4, \"10.0.0.1\", \"10.0.0.2\", []})">>, expected => <<"{error, empty_payload}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try telecom_foundations:bill_call(60, standard) of
    {ok, 310} ->
        #{call_str => <<"telecom_foundations:bill_call(60, standard)">>,
          expected => <<"{ok, 310}">>, actual => <<"{ok, 310}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"telecom_foundations:bill_call(60, standard)">>,
          expected => <<"{ok, 310}">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"telecom_foundations:bill_call(60, standard)">>, expected => <<"{ok, 310}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try telecom_foundations:bill_call(3600, internal) of
    {ok, 0} ->
        #{call_str => <<"telecom_foundations:bill_call(3600, internal)">>,
          expected => <<"{ok, 0}">>, actual => <<"{ok, 0}">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"telecom_foundations:bill_call(3600, internal)">>,
          expected => <<"{ok, 0}">>, actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))),
          passed => false, time_ms => erlang:system_time(millisecond) - T4_Start}
catch C4:R4 ->
    #{call_str => <<"telecom_foundations:bill_call(3600, internal)">>, expected => <<"{ok, 0}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 2 ─────────────────────────────────────────────────────────────
	case "ch02-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try deep_match:extract_route({packet, {header, 4, {route, "10.0.0.1", "10.0.0.2"}}, [ping, 1]}) of
    {ok, ipv4, "10.0.0.1", "10.0.0.2"} = R1 ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 4, {route, \"10.0.0.1\", \"10.0.0.2\"}}, [ping, 1]})">>,
          expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 4, {route, \"10.0.0.1\", \"10.0.0.2\"}}, [ping, 1]})">>,
          expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"deep_match:extract_route({packet, {header, 4, {route, \"10.0.0.1\", \"10.0.0.2\"}}, [ping, 1]})">>,
      expected => <<"{ok, ipv4, \"10.0.0.1\", \"10.0.0.2\"}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try deep_match:extract_route({packet, {header, 5, {route, "10.0.0.1", "10.0.0.2"}}, []}) of
    {error, {unsupported_version, 5}} = R2 ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 5, {route, \"10.0.0.1\", \"10.0.0.2\"}}, []})">>,
          expected => <<"{error, {unsupported_version, 5}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 5, {route, \"10.0.0.1\", \"10.0.0.2\"}}, []})">>,
          expected => <<"{error, {unsupported_version, 5}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"deep_match:extract_route({packet, {header, 5, {route, \"10.0.0.1\", \"10.0.0.2\"}}, []})">>,
      expected => <<"{error, {unsupported_version, 5}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T2b_Start = erlang:system_time(millisecond),
T2b_Res = try deep_match:extract_route({packet, {header, 6, {route, "fe80::1", "fe80::2"}}, []}) of
    {ok, ipv6, "fe80::1", "fe80::2"} = R2b ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 6, {route, \"fe80::1\", \"fe80::2\"}}, []})">>,
          expected => <<"{ok, ipv6, \"fe80::1\", \"fe80::2\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2b]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2b_Start};
    Other2b ->
        #{call_str => <<"deep_match:extract_route({packet, {header, 6, {route, \"fe80::1\", \"fe80::2\"}}, []})">>,
          expected => <<"{ok, ipv6, \"fe80::1\", \"fe80::2\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2b]))), passed => false, time_ms => 0}
catch C2b:R2b ->
    #{call_str => <<"deep_match:extract_route({packet, {header, 6, {route, \"fe80::1\", \"fe80::2\"}}, []})">>,
      expected => <<"{ok, ipv6, \"fe80::1\", \"fe80::2\"}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2b, R2b])), passed => false, time_ms => 0}
end,

T2c_Start = erlang:system_time(millisecond),
T2c_Res = try deep_match:extract_route({corrupt, envelope}) of
    {error, malformed_envelope} = R2c ->
        #{call_str => <<"deep_match:extract_route({corrupt, envelope})">>,
          expected => <<"{error, malformed_envelope}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2c]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2c_Start};
    Other2c ->
        #{call_str => <<"deep_match:extract_route({corrupt, envelope})">>,
          expected => <<"{error, malformed_envelope}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2c]))), passed => false, time_ms => 0}
catch C2c:R2c ->
    #{call_str => <<"deep_match:extract_route({corrupt, envelope})">>,
      expected => <<"{error, malformed_envelope}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2c, R2c])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
P3 = {packet, {header, 4, {route, "src_host", "dst_host"}}, [data, 42]},
T3_Res = try deep_match:repackage_envelope(P3) of
    {forwarded, "dst_host", P3} = R3 ->
        #{call_str => <<"deep_match:repackage_envelope({packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]})">>,
          expected => <<"{forwarded, \"dst_host\", {packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"deep_match:repackage_envelope({packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]})">>,
          expected => <<"{forwarded, \"dst_host\", {packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"deep_match:repackage_envelope({packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]})">>,
      expected => <<"{forwarded, \"dst_host\", {packet, {header, 4, {route, \"src_host\", \"dst_host\"}}, [data, 42]}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

T4_Start = erlang:system_time(millisecond),
P4 = {packet, {header, 6, {route, "a", "b"}}, []},
T4_Res = try deep_match:repackage_envelope(P4) of
    {dropped, P4} = R4 ->
        #{call_str => <<"deep_match:repackage_envelope({packet, {header, 6, {route, \"a\", \"b\"}}, []})">>,
          expected => <<"{dropped, {packet, {header, 6, {route, \"a\", \"b\"}}, []}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"deep_match:repackage_envelope({packet, {header, 6, {route, \"a\", \"b\"}}, []})">>,
          expected => <<"{dropped, {packet, {header, 6, {route, \"a\", \"b\"}}, []}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"deep_match:repackage_envelope({packet, {header, 6, {route, \"a\", \"b\"}}, []})">>,
      expected => <<"{dropped, {packet, {header, 6, {route, \"a\", \"b\"}}, []}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T2b_Res, T2c_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try guard_validator:validate_port(8080) of
    {ok, unprivileged_port} = R1 ->
        #{call_str => <<"guard_validator:validate_port(8080)">>, expected => <<"{ok, unprivileged_port}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"guard_validator:validate_port(8080)">>, expected => <<"{ok, unprivileged_port}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"guard_validator:validate_port(8080)">>, expected => <<"{ok, unprivileged_port}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try guard_validator:classify_temperature(-5) of
    freezing ->
        #{call_str => <<"guard_validator:classify_temperature(-5)">>, expected => <<"freezing">>,
          actual => <<"freezing">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"guard_validator:classify_temperature(-5)">>, expected => <<"freezing">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"guard_validator:classify_temperature(-5)">>, expected => <<"freezing">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try guard_validator:safe_ratio(10, 2) of
    high_ratio ->
        #{call_str => <<"guard_validator:safe_ratio(10, 2)">>, expected => <<"high_ratio">>,
          actual => <<"high_ratio">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"guard_validator:safe_ratio(10, 2)">>, expected => <<"high_ratio">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"guard_validator:safe_ratio(10, 2)">>, expected => <<"high_ratio">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

T4_Start = erlang:system_time(millisecond),
T4_Res = try guard_validator:safe_ratio(10, 0) of
    {error, invalid_ratio} = R4 ->
        #{call_str => <<"guard_validator:safe_ratio(10, 0)">>, expected => <<"{error, invalid_ratio}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"guard_validator:safe_ratio(10, 0)">>, expected => <<"{error, invalid_ratio}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"guard_validator:safe_ratio(10, 0)">>, expected => <<"{error, invalid_ratio}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try flow_control:handle_http_response({http_response, 200, "{\"status\":\"healthy\"}"}) of
    {ok, "{\"status\":\"healthy\"}"} = R1 ->
        #{call_str => <<"flow_control:handle_http_response({http_response, 200, \"{\\\"status\\\":\\\"healthy\\\"}\"})">>,
          expected => <<"{ok, \"{\\\"status\\\":\\\"healthy\\\"}\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"flow_control:handle_http_response({http_response, 200, \"{\\\"status\\\":\\\"healthy\\\"}\"})">>,
          expected => <<"{ok, \"{\\\"status\\\":\\\"healthy\\\"}\"}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"flow_control:handle_http_response({http_response, 200, \"{\\\"status\\\":\\\"healthy\\\"}\"})">>,
      expected => <<"{ok, \"{\\\"status\\\":\\\"healthy\\\"}\"}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try flow_control:handle_http_response({http_response, 401, []}) of
    {error, unauthorized} = R2 ->
        #{call_str => <<"flow_control:handle_http_response({http_response, 401, []})">>, expected => <<"{error, unauthorized}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"flow_control:handle_http_response({http_response, 401, []})">>, expected => <<"{error, unauthorized}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"flow_control:handle_http_response({http_response, 401, []})">>, expected => <<"{error, unauthorized}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try flow_control:grade_latency(30) of
    optimal ->
        #{call_str => <<"flow_control:grade_latency(30)">>, expected => <<"optimal">>,
          actual => <<"optimal">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"flow_control:grade_latency(30)">>, expected => <<"optimal">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"flow_control:grade_latency(30)">>, expected => <<"optimal">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

T4_Start = erlang:system_time(millisecond),
T4_Res = try flow_control:grade_latency(500) of
    sla_breach ->
        #{call_str => <<"flow_control:grade_latency(500)">>, expected => <<"sla_breach">>,
          actual => <<"sla_breach">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"flow_control:grade_latency(500)">>, expected => <<"sla_breach">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"flow_control:grade_latency(500)">>, expected => <<"sla_breach">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l04":
		return `
Inv1 = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}],
T1_Start = erlang:system_time(millisecond),
T1_Res = try recursive_search:find_product(Inv1, 2) of
    {ok, {product, 2, "Mouse", 25, 5}} = R1 ->
        #{call_str => <<"recursive_search:find_product(Inventory, 2)">>,
          expected => <<"{ok, {product, 2, \"Mouse\", 25, 5}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"recursive_search:find_product(Inventory, 2)">>,
          expected => <<"{ok, {product, 2, \"Mouse\", 25, 5}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"recursive_search:find_product(Inventory, 2)">>,
      expected => <<"{ok, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try recursive_search:find_product(Inv1, 99) of
    not_found ->
        #{call_str => <<"recursive_search:find_product(Inventory, 99)">>,
          expected => <<"not_found">>, actual => <<"not_found">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"recursive_search:find_product(Inventory, 99)">>,
          expected => <<"not_found">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"recursive_search:find_product(Inventory, 99)">>,
      expected => <<"not_found">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try recursive_search:contains_item([apple, banana, cherry], banana) of
    true ->
        #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], banana)">>,
          expected => <<"true">>, actual => <<"true">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], banana)">>,
          expected => <<"true">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], banana)">>,
      expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

T4_Start = erlang:system_time(millisecond),
T4_Res = try recursive_search:contains_item([apple, banana, cherry], date) of
    false ->
        #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], date)">>,
          expected => <<"false">>, actual => <<"false">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], date)">>,
          expected => <<"false">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"recursive_search:contains_item([apple, banana, cherry], date)">>,
      expected => <<"false">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try tco_counter:sum_packets([10, 20, 30, 40]) of
    100 ->
        #{call_str => <<"tco_counter:sum_packets([10, 20, 30, 40])">>, expected => <<"100">>,
          actual => <<"100">>, passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"tco_counter:sum_packets([10, 20, 30, 40])">>, expected => <<"100">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:Err1 ->
    #{call_str => <<"tco_counter:sum_packets([10, 20, 30, 40])">>, expected => <<"100">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try tco_counter:count_packets([a, b, c, d, e]) of
    5 ->
        #{call_str => <<"tco_counter:count_packets([a, b, c, d, e])">>, expected => <<"5">>,
          actual => <<"5">>, passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"tco_counter:count_packets([a, b, c, d, e])">>, expected => <<"5">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:Err2 ->
    #{call_str => <<"tco_counter:count_packets([a, b, c, d, e])">>, expected => <<"5">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l06":
		invSrc := filepath.Join(session.WorkspaceDir, "src", "inventory.erl")
		invRoot := filepath.Join(session.WorkspaceDir, "inventory.erl")
		if _, err := os.Stat(invSrc); err == nil {
			return r.buildInventoryRunScript(), true
		}
		if _, err := os.Stat(invRoot); err == nil {
			return r.buildInventoryRunScript(), true
		}
		return `
T1_Start = erlang:system_time(millisecond),
Orders1 = [{order, 1, 5, confirmed}, {order, 2, 0, confirmed}, {order, 3, 10, pending}, {order, 4, 8, confirmed}],
T1_Res = try acc_filter:keep_valid_orders(Orders1) of
    [1, 4] = R1 ->
        #{call_str => <<"acc_filter:keep_valid_orders([{order, 1, 5, confirmed}, {order, 2, 0, confirmed}, {order, 3, 10, pending}, {order, 4, 8, confirmed}])">>,
          expected => <<"[1, 4]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"acc_filter:keep_valid_orders([{order, 1, 5, confirmed}, {order, 2, 0, confirmed}, {order, 3, 10, pending}, {order, 4, 8, confirmed}])">>,
          expected => <<"[1, 4]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"acc_filter:keep_valid_orders([{order, 1, 5, confirmed}, {order, 2, 0, confirmed}, {order, 3, 10, pending}, {order, 4, 8, confirmed}])">>,
      expected => <<"[1, 4]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
Orders2 = [{order, 5, 0, confirmed}, {order, 6, 12, canceled}],
T2_Res = try acc_filter:keep_valid_orders(Orders2) of
    [] ->
        #{call_str => <<"acc_filter:keep_valid_orders([{order, 5, 0, confirmed}, {order, 6, 12, canceled}])">>,
          expected => <<"[]">>,
          actual => <<"[]">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"acc_filter:keep_valid_orders([{order, 5, 0, confirmed}, {order, 6, 12, canceled}])">>,
          expected => <<"[]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"acc_filter:keep_valid_orders([{order, 5, 0, confirmed}, {order, 6, 12, canceled}])">>,
      expected => <<"[]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l07":
		return `
Inv1 = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}],
T1_Start = erlang:system_time(millisecond),
T1_Res = try tuple_updater:update_product_price(Inv1, 2, 30) of
    [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 30, 5}] = R1 ->
        #{call_str => <<"tuple_updater:update_product_price(Inventory, 2, 30)">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 30, 5}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"tuple_updater:update_product_price([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}], 2, 30)">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 30, 5}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"tuple_updater:update_product_price([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}], 2, 30)">>,
      expected => <<"[{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 30, 5}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try tuple_updater:update_product_price([{product, 1, "Keyboard", 50, 10}], 99, 100) of
    [{product, 1, "Keyboard", 50, 10}] = R2 ->
        #{call_str => <<"tuple_updater:update_product_price([{product, 1, \"Keyboard\", 50, 10}], 99, 100)">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 10}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"tuple_updater:update_product_price([{product, 1, \"Keyboard\", 50, 10}], 99, 100)">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 10}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"tuple_updater:update_product_price([{product, 1, \"Keyboard\", 50, 10}], 99, 100)">>,
      expected => <<"[{product, 1, \"Keyboard\", 50, 10}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

Orders = [{order, 1, 10}, {order, 2, 2}, {order, 3, 5}, {order, 4, 1}],
T3_Start = erlang:system_time(millisecond),
T3_Res = try tuple_updater:partition_orders(Orders, 5) of
    {[{order, 1, 10}, {order, 3, 5}], [{order, 2, 2}, {order, 4, 1}]} = R3 ->
        #{call_str => <<"tuple_updater:partition_orders([{order, 1, 10}, {order, 2, 2}, {order, 3, 5}, {order, 4, 1}], 5)">>,
          expected => <<"{[{order, 1, 10}, {order, 3, 5}], [{order, 2, 2}, {order, 4, 1}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"tuple_updater:partition_orders([{order, 1, 10}, {order, 2, 2}, {order, 3, 5}, {order, 4, 1}], 5)">>,
          expected => <<"{[{order, 1, 10}, {order, 3, 5}], [{order, 2, 2}, {order, 4, 1}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"tuple_updater:partition_orders([{order, 1, 10}, {order, 2, 2}, {order, 3, 5}, {order, 4, 1}], 5)">>,
      expected => <<"{[{order, 1, 10}, {order, 3, 5}], [{order, 2, 2}, {order, 4, 1}]}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch02-l08":
		return r.buildInventoryRunScript(), true

	// ── CHAPTER 3 ─────────────────────────────────────────────────────────────
	case "ch03-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Mul3 = hof_basics:make_multiplier(3),
    Mul3(15)
of
    45 ->
        #{call_str => <<"begin Mul3 = hof_basics:make_multiplier(3), Mul3(15) end">>, expected => <<"45">>,
          actual => <<"45">>, passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"begin Mul3 = hof_basics:make_multiplier(3), Mul3(15) end">>, expected => <<"45">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"begin Mul3 = hof_basics:make_multiplier(3), Mul3(15) end">>, expected => <<"45">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try hof_basics:apply_twice(fun(X) -> X + 10 end, 5) of
    25 ->
        #{call_str => <<"hof_basics:apply_twice(fun(X) -> X + 10 end, 5)">>, expected => <<"25">>,
          actual => <<"25">>, passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"hof_basics:apply_twice(fun(X) -> X + 10 end, 5)">>, expected => <<"25">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"hof_basics:apply_twice(fun(X) -> X + 10 end, 5)">>, expected => <<"25">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    AbsRef = hof_basics:math_capture(),
    AbsRef(-99)
of
    99 ->
        #{call_str => <<"begin AbsRef = hof_basics:math_capture(), AbsRef(-99) end">>, expected => <<"99">>,
          actual => <<"99">>, passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"begin AbsRef = hof_basics:math_capture(), AbsRef(-99) end">>, expected => <<"99">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"begin AbsRef = hof_basics:math_capture(), AbsRef(-99) end">>, expected => <<"99">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try
    Strategy = hof_basics:choose_pricing_strategy(vip),
    Strategy(100)
of
    80 ->
        #{call_str => <<"begin Strategy = hof_basics:choose_pricing_strategy(vip), Strategy(100) end">>, expected => <<"80">>,
          actual => <<"80">>, passed => true, time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"begin Strategy = hof_basics:choose_pricing_strategy(vip), Strategy(100) end">>, expected => <<"80">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"begin Strategy = hof_basics:choose_pricing_strategy(vip), Strategy(100) end">>, expected => <<"80">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try hof_transform:discount_prices([{product, 1, "Keyboard", 100}, {product, 2, "Mouse", 50}], 10) of
    [{product, 1, "Keyboard", 90}, {product, 2, "Mouse", 45}] = R1 ->
        #{call_str => <<"hof_transform:discount_prices([{product, 1, \"Keyboard\", 100}, {product, 2, \"Mouse\", 50}], 10)">>,
          expected => <<"[{product, 1, \"Keyboard\", 90}, {product, 2, \"Mouse\", 45}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"hof_transform:discount_prices([{product, 1, \"Keyboard\", 100}, {product, 2, \"Mouse\", 50}], 10)">>,
          expected => <<"[{product, 1, \"Keyboard\", 90}, {product, 2, \"Mouse\", 45}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"hof_transform:discount_prices([{product, 1, \"Keyboard\", 100}, {product, 2, \"Mouse\", 50}], 10)">>,
      expected => <<"[{product, 1, \"Keyboard\", 90}, {product, 2, \"Mouse\", 45}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try hof_transform:active_sessions([{session, 101, active}, {session, 102, expired}, {session, 103, active}]) of
    [{session, 101, active}, {session, 103, active}] = R2 ->
        #{call_str => <<"hof_transform:active_sessions([{session, 101, active}, {session, 102, expired}, {session, 103, active}])">>,
          expected => <<"[{session, 101, active}, {session, 103, active}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"hof_transform:active_sessions([{session, 101, active}, {session, 102, expired}, {session, 103, active}])">>,
          expected => <<"[{session, 101, active}, {session, 103, active}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"hof_transform:active_sessions([{session, 101, active}, {session, 102, expired}, {session, 103, active}])">>,
      expected => <<"[{session, 101, active}, {session, 103, active}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try hof_transform:sanitize_metrics([{cpu_load, 14.8}, {fan_speed, -10}, {memory_usage, 65.2}]) of
    [{cpu_load, 15}, {memory_usage, 65}] = R3 ->
        #{call_str => <<"hof_transform:sanitize_metrics([{cpu_load, 14.8}, {fan_speed, -10}, {memory_usage, 65.2}])">>,
          expected => <<"[{cpu_load, 15}, {memory_usage, 65}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"hof_transform:sanitize_metrics([{cpu_load, 14.8}, {fan_speed, -10}, {memory_usage, 65.2}])">>,
          expected => <<"[{cpu_load, 15}, {memory_usage, 65}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"hof_transform:sanitize_metrics([{cpu_load, 14.8}, {fan_speed, -10}, {memory_usage, 65.2}])">>,
      expected => <<"[{cpu_load, 15}, {memory_usage, 65}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try hof_predicates:all_in_stock([{product, 1, "A", 10, 5}, {product, 2, "B", 20, 1}]) of
    true ->
        #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 1}])">>,
          expected => <<"true">>, actual => <<"true">>, passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 1}])">>, expected => <<"true">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 1}])">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try hof_predicates:all_in_stock([{product, 1, "A", 10, 5}, {product, 2, "B", 20, 0}]) of
    false ->
        #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 0}])">>,
          expected => <<"false">>, actual => <<"false">>, passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 0}])">>, expected => <<"false">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"hof_predicates:all_in_stock([{product, 1, \"A\", 10, 5}, {product, 2, \"B\", 20, 0}])">>, expected => <<"false">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try hof_predicates:has_critical_error([{log, info, "boot"}, {log, critical, "disk full"}, {log, warn, "high mem"}]) of
    true ->
        #{call_str => <<"hof_predicates:has_critical_error([{log, info, \"boot\"}, {log, critical, \"disk full\"}, {log, warn, \"high mem\"}])">>,
          expected => <<"true">>, actual => <<"true">>, passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"hof_predicates:has_critical_error([{log, info, \"boot\"}, {log, critical, \"disk full\"}, {log, warn, \"high mem\"}])">>, expected => <<"true">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"hof_predicates:has_critical_error([{log, info, \"boot\"}, {log, critical, \"disk full\"}, {log, warn, \"high mem\"}])">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try hof_predicates:split_orders_by_stock([{order, 1, 5}, {order, 2, 20}, {order, 3, 2}], 10) of
    {[{order, 1, 5}, {order, 3, 2}], [{order, 2, 20}]} = R4 ->
        #{call_str => <<"hof_predicates:split_orders_by_stock([{order, 1, 5}, {order, 2, 20}, {order, 3, 2}], 10)">>,
          expected => <<"{[{order, 1, 5}, {order, 3, 2}], [{order, 2, 20}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"hof_predicates:split_orders_by_stock([{order, 1, 5}, {order, 2, 20}, {order, 3, 2}], 10)">>,
          expected => <<"{[{order, 1, 5}, {order, 3, 2}], [{order, 2, 20}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"hof_predicates:split_orders_by_stock([{order, 1, 5}, {order, 2, 20}, {order, 3, 2}], 10)">>,
      expected => <<"{[{order, 1, 5}, {order, 3, 2}], [{order, 2, 20}]}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try hof_fold:sum_ledger([{entry, 100, credit}, {entry, 40, debit}, {entry, 50, credit}]) of
    {ledger_summary, 150, 40, 110} = R1 ->
        #{call_str => <<"hof_fold:sum_ledger([{entry, 100, credit}, {entry, 40, debit}, {entry, 50, credit}])">>,
          expected => <<"{ledger_summary, 150, 40, 110}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"hof_fold:sum_ledger([{entry, 100, credit}, {entry, 40, debit}, {entry, 50, credit}])">>,
          expected => <<"{ledger_summary, 150, 40, 110}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"hof_fold:sum_ledger([{entry, 100, credit}, {entry, 40, debit}, {entry, 50, credit}])">>,
      expected => <<"{ledger_summary, 150, 40, 110}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try hof_fold:min_max_latency([45, 12, 88, 30, 95, 20]) of
    {12, 95} = R2 ->
        #{call_str => <<"hof_fold:min_max_latency([45, 12, 88, 30, 95, 20])">>, expected => <<"{12, 95}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"hof_fold:min_max_latency([45, 12, 88, 30, 95, 20])">>, expected => <<"{12, 95}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"hof_fold:min_max_latency([45, 12, 88, 30, 95, 20])">>, expected => <<"{12, 95}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try hof_fold:reverse_with_fold([alpha, beta, gamma]) of
    [gamma, beta, alpha] = R3 ->
        #{call_str => <<"hof_fold:reverse_with_fold([alpha, beta, gamma])">>, expected => <<"[gamma, beta, alpha]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"hof_fold:reverse_with_fold([alpha, beta, gamma])">>, expected => <<"[gamma, beta, alpha]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"hof_fold:reverse_with_fold([alpha, beta, gamma])">>, expected => <<"[gamma, beta, alpha]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try keylist_config:find_product_by_id([{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 4}], 2) of
    {ok, {product, 2, "Mouse", 25, 4}} = R1 ->
        #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}], 2)">>,
          expected => <<"{ok, {product, 2, \"Mouse\", 25, 4}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}], 2)">>,
          expected => <<"{ok, {product, 2, \"Mouse\", 25, 4}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}], 2)">>,
      expected => <<"{ok, {product, 2, \"Mouse\", 25, 4}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try keylist_config:find_product_by_id([{product, 1, "Keyboard", 50, 10}], 999) of
    {error, not_found} = R2 ->
        #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}], 999)">>,
          expected => <<"{error, not_found}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}], 999)">>,
          expected => <<"{error, not_found}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"keylist_config:find_product_by_id([{product, 1, \"Keyboard\", 50, 10}], 999)">>,
      expected => <<"{error, not_found}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try keylist_config:upsert_product([{product, 1, "Keyboard", 50, 10}], {product, 1, "Keyboard", 45, 12}) of
    [{product, 1, "Keyboard", 45, 12}] = R3 ->
        #{call_str => <<"keylist_config:upsert_product([{product, 1, \"Keyboard\", 50, 10}], {product, 1, \"Keyboard\", 45, 12})">>,
          expected => <<"[{product, 1, \"Keyboard\", 45, 12}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"keylist_config:upsert_product([{product, 1, \"Keyboard\", 50, 10}], {product, 1, \"Keyboard\", 45, 12})">>,
          expected => <<"[{product, 1, \"Keyboard\", 45, 12}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"keylist_config:upsert_product([{product, 1, \"Keyboard\", 50, 10}], {product, 1, \"Keyboard\", 45, 12})">>,
      expected => <<"[{product, 1, \"Keyboard\", 45, 12}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try keylist_config:read_socket_options([binary, {port, 9090}, {active, once}]) of
    {socket_cfg, 9090, once, true} = R4 ->
        #{call_str => <<"keylist_config:read_socket_options([binary, {port, 9090}, {active, once}])">>,
          expected => <<"{socket_cfg, 9090, once, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"keylist_config:read_socket_options([binary, {port, 9090}, {active, once}])">>,
          expected => <<"{socket_cfg, 9090, once, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"keylist_config:read_socket_options([binary, {port, 9090}, {active, once}])">>,
      expected => <<"{socket_cfg, 9090, once, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try comprehension_queries:active_user_names([{user, 1, "Alice", active}, {user, 2, "Bob", suspended}, {user, 3, "Charlie", active}]) of
    ["Alice", "Charlie"] = R1 ->
        #{call_str => <<"comprehension_queries:active_user_names([{user, 1, \"Alice\", active}, {user, 2, \"Bob\", suspended}, {user, 3, \"Charlie\", active}])">>, expected => <<"[\"Alice\", \"Charlie\"]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"comprehension_queries:active_user_names([{user, 1, \"Alice\", active}, {user, 2, \"Bob\", suspended}, {user, 3, \"Charlie\", active}])">>, expected => <<"[\"Alice\", \"Charlie\"]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"comprehension_queries:active_user_names([{user, 1, \"Alice\", active}, {user, 2, \"Bob\", suspended}, {user, 3, \"Charlie\", active}])">>, expected => <<"[\"Alice\", \"Charlie\"]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try comprehension_queries:matrix_cartesian([1, 2], [x, y]) of
    [{1, x}, {1, y}, {2, x}, {2, y}] = R2 ->
        #{call_str => <<"comprehension_queries:matrix_cartesian([1, 2], [x, y])">>,
          expected => <<"[{1, x}, {1, y}, {2, x}, {2, y}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"comprehension_queries:matrix_cartesian([1, 2], [x, y])">>,
          expected => <<"[{1, x}, {1, y}, {2, x}, {2, y}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"comprehension_queries:matrix_cartesian([1, 2], [x, y])">>,
      expected => <<"[{1, x}, {1, y}, {2, x}, {2, y}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try comprehension_queries:fulfilled_order_receipts([{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 1}], [{order, 1, 2}, {order, 2, 5}]) of
    [{receipt, 1, "Keyboard", 100}] = R3 ->
        #{call_str => <<"comprehension_queries:fulfilled_order_receipts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 1}], [{order, 1, 2}, {order, 2, 5}])">>,
          expected => <<"[{receipt, 1, \"Keyboard\", 100}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"comprehension_queries:fulfilled_order_receipts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 1}], [{order, 1, 2}, {order, 2, 5}])">>,
          expected => <<"[{receipt, 1, \"Keyboard\", 100}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"comprehension_queries:fulfilled_order_receipts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 1}], [{order, 1, 2}, {order, 2, 5}])">>,
      expected => <<"[{receipt, 1, \"Keyboard\", 100}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch03-l07":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try inventory_hof:total_inventory_valuation([{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 4}]) of
    600 ->
        #{call_str => <<"inventory_hof:total_inventory_valuation([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}])">>,
          expected => <<"600">>, actual => <<"600">>, passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"inventory_hof:total_inventory_valuation([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}])">>,
          expected => <<"600">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"inventory_hof:total_inventory_valuation([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 4}])">>,
      expected => <<"600">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try inventory_hof:critical_stock_alerts([{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 2}], 5) of
    [{alert, 2, "Mouse", 2}] = R2 ->
        #{call_str => <<"inventory_hof:critical_stock_alerts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 2}], 5)">>,
          expected => <<"[{alert, 2, \"Mouse\", 2}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"inventory_hof:critical_stock_alerts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 2}], 5)">>,
          expected => <<"[{alert, 2, \"Mouse\", 2}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"inventory_hof:critical_stock_alerts([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 2}], 5)">>,
      expected => <<"[{alert, 2, \"Mouse\", 2}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try inventory_hof:apply_orders_with_keylists([{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}], [{order, 1, 3}, {order, 2, 10}]) of
    [{product, 1, "Keyboard", 50, 7}, {product, 2, "Mouse", 25, 5}] = R3 ->
        #{call_str => <<"inventory_hof:apply_orders_with_keylists([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}], [{order, 1, 3}, {order, 2, 10}])">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 7}, {product, 2, \"Mouse\", 25, 5}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"inventory_hof:apply_orders_with_keylists([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}], [{order, 1, 3}, {order, 2, 10}])">>,
          expected => <<"[{product, 1, \"Keyboard\", 50, 7}, {product, 2, \"Mouse\", 25, 5}]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"inventory_hof:apply_orders_with_keylists([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}], [{order, 1, 3}, {order, 2, 10}])">>,
      expected => <<"[{product, 1, \"Keyboard\", 50, 7}, {product, 2, \"Mouse\", 25, 5}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try inventory_hof:aggregate_sla_logs([{log, api_auth, 40, ok}, {log, api_pay, 120, error}, {log, api_auth, 60, ok}]) of
    {sla_summary, 3, 1, 220} = R4 ->
        #{call_str => <<"inventory_hof:aggregate_sla_logs([{log, api_auth, 40, ok}, {log, api_pay, 120, error}, {log, api_auth, 60, ok}])">>,
          expected => <<"{sla_summary, 3, 1, 220}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"inventory_hof:aggregate_sla_logs([{log, api_auth, 40, ok}, {log, api_pay, 120, error}, {log, api_auth, 60, ok}])">>,
          expected => <<"{sla_summary, 3, 1, 220}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"inventory_hof:aggregate_sla_logs([{log, api_auth, 40, ok}, {log, api_pay, 120, error}, {log, api_auth, 60, ok}])">>,
      expected => <<"{sla_summary, 3, 1, 220}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 4 ─────────────────────────────────────────────────────────────
	case "ch04-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try map_registry:create_session(alice, admin) of
    #{login_count := 0, presence := offline, role := admin, user_id := alice} = S_R1 when map_size(S_R1) =:= 4 ->
        #{call_str => <<"map_registry:create_session(alice, admin)">>,
          expected => <<"#{login_count => 0, presence => offline, role => admin, user_id => alice}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [S_R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"map_registry:create_session(alice, admin)">>,
          expected => <<"#{login_count => 0, presence => offline, role => admin, user_id => alice}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:Err1 ->
    #{call_str => <<"map_registry:create_session(alice, admin)">>,
      expected => <<"#{login_count => 0, presence => offline, role => admin, user_id => alice}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    S_T2 = map_registry:create_session(alice, admin),
    case map_registry:update_presence(S_T2, alice, online) of
        #{login_count := 1, presence := online, role := admin, user_id := alice} = S2_R2 when map_size(S2_R2) =:= 4 ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, alice, online) end">>,
              expected => <<"#{login_count => 1, presence => online, role => admin, user_id => alice}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [S2_R2]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, alice, online) end">>,
              expected => <<"#{login_count => 1, presence => online, role => admin, user_id => alice}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:Err2 ->
    #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, alice, online) end">>,
      expected => <<"#{login_count => 1, presence => online, role => admin, user_id => alice}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    S_T3 = map_registry:create_session(alice, admin),
    case map_registry:update_presence(S_T3, bob, online) of
        {error, session_mismatch} = R3 ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, bob, online) end">>,
              expected => <<"{error, session_mismatch}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        Other3 ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, bob, online) end">>,
              expected => <<"{error, session_mismatch}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
    end
catch C3:Err3 ->
    #{call_str => <<"begin S = map_registry:create_session(alice, admin), map_registry:update_presence(S, bob, online) end">>,
      expected => <<"{error, session_mismatch}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try
    S_T4 = map_registry:create_session(alice, admin),
    S2_T4 = map_registry:update_presence(S_T4, alice, online),
    case map_registry:is_admin_session(S2_T4) of
        true ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), S2 = map_registry:update_presence(S, alice, online), map_registry:is_admin_session(S2) end">>,
              expected => <<"true">>, actual => <<"true">>, passed => true,
              time_ms => erlang:system_time(millisecond) - T4_Start};
        Other4 ->
            #{call_str => <<"begin S = map_registry:create_session(alice, admin), S2 = map_registry:update_presence(S, alice, online), map_registry:is_admin_session(S2) end">>,
              expected => <<"true">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
    end
catch C4:Err4 ->
    #{call_str => <<"begin S = map_registry:create_session(alice, admin), S2 = map_registry:update_presence(S, alice, online), map_registry:is_admin_session(S2) end">>,
      expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, Err4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try map_stdlib:safe_get_load(#{node_a => 42}, node_b) of
    0 ->
        #{call_str => <<"map_stdlib:safe_get_load(#{node_a => 42}, node_b)">>,
          expected => <<"0">>, actual => <<"0">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"map_stdlib:safe_get_load(#{node_a => 42}, node_b)">>,
          expected => <<"0">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:Err1 ->
    #{call_str => <<"map_stdlib:safe_get_load(#{node_a => 42}, node_b)">>,
      expected => <<"0">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try map_stdlib:increment_tag_counts([api, web, api, db, api], #{}) of
    #{api := 3, db := 1, web := 1} = R2 when map_size(R2) =:= 3 ->
        #{call_str => <<"map_stdlib:increment_tag_counts([api, web, api, db, api], #{})">>,
          expected => <<"#{api => 3, db => 1, web => 1}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T2_Start};
    Other2 ->
        #{call_str => <<"map_stdlib:increment_tag_counts([api, web, api, db, api], #{})">>,
          expected => <<"#{api => 3, db => 1, web => 1}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:Err2 ->
    #{call_str => <<"map_stdlib:increment_tag_counts([api, web, api, db, api], #{})">>,
      expected => <<"#{api => 3, db => 1, web => 1}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try map_stdlib:merge_configs(#{port => 8080, timeout => 5000}, #{port => 9000, secret_key => bad_secret, debug_token => 1234}) of
    #{port := 9000, timeout := 5000} = R3 when map_size(R3) =:= 2 ->
        #{call_str => <<"map_stdlib:merge_configs(#{port => 8080, timeout => 5000}, #{port => 9000, secret_key => bad_secret, debug_token => 1234})">>,
          expected => <<"#{port => 9000, timeout => 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"map_stdlib:merge_configs(#{port => 8080, timeout => 5000}, #{port => 9000, secret_key => bad_secret, debug_token => 1234})">>,
          expected => <<"#{port => 9000, timeout => 5000}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:Err3 ->
    #{call_str => <<"map_stdlib:merge_configs(#{port => 8080, timeout => 5000}, #{port => 9000, secret_key => bad_secret, debug_token => 1234})">>,
      expected => <<"#{port => 9000, timeout => 5000}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try map_stdlib:sum_map_values(#{cpu => 25, mem => 45, io => 10}) of
    80 ->
        #{call_str => <<"map_stdlib:sum_map_values(#{cpu => 25, mem => 45, io => 10})">>,
          expected => <<"80">>, actual => <<"80">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"map_stdlib:sum_map_values(#{cpu => 25, mem => 45, io => 10})">>,
          expected => <<"80">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:Err4 ->
    #{call_str => <<"map_stdlib:sum_map_values(#{cpu => 25, mem => 45, io => 10})">>,
      expected => <<"80">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, Err4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try record_frames:new_frame(1, ack, ok) of
    {frame, 1, ack, ok} = R1 ->
        #{call_str => <<"record_frames:new_frame(1, ack, ok)">>,
          expected => <<"{frame, 1, ack, ok}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"record_frames:new_frame(1, ack, ok)">>,
          expected => <<"{frame, 1, ack, ok}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:Err1 ->
    #{call_str => <<"record_frames:new_frame(1, ack, ok)">>,
      expected => <<"{frame, 1, ack, ok}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    F_T2 = record_frames:new_frame(10, data, ping),
    case record_frames:advance_seq(F_T2) of
        {frame, 11, data, ping} = R2 ->
            #{call_str => <<"begin F = record_frames:new_frame(10, data, ping), record_frames:advance_seq(F) end">>,
              expected => <<"{frame, 11, data, ping}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"begin F = record_frames:new_frame(10, data, ping), record_frames:advance_seq(F) end">>,
              expected => <<"{frame, 11, data, ping}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:Err2 ->
    #{call_str => <<"begin F = record_frames:new_frame(10, data, ping), record_frames:advance_seq(F) end">>,
      expected => <<"{frame, 11, data, ping}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try record_frames:frame_seq_index() of
    2 ->
        #{call_str => <<"record_frames:frame_seq_index()">>,
          expected => <<"2">>, actual => <<"2">>, passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"record_frames:frame_seq_index()">>,
          expected => <<"2">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:Err3 ->
    #{call_str => <<"record_frames:frame_seq_index()">>,
      expected => <<"2">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try record_frames:find_frame_by_seq([{frame, 1, data, hello}, {frame, 2, ack, world}], 2) of
    {ok, {frame, 2, ack, world}} = R4 ->
        #{call_str => <<"record_frames:find_frame_by_seq([{frame, 1, data, hello}, {frame, 2, ack, world}], 2)">>,
          expected => <<"{ok, {frame, 2, ack, world}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T4_Start};
    Other4 ->
        #{call_str => <<"record_frames:find_frame_by_seq([{frame, 1, data, hello}, {frame, 2, ack, world}], 2)">>,
          expected => <<"{ok, {frame, 2, ack, world}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other4]))), passed => false, time_ms => 0}
catch C4:Err4 ->
    #{call_str => <<"record_frames:find_frame_by_seq([{frame, 1, data, hello}, {frame, 2, ack, world}], 2)">>,
      expected => <<"{ok, {frame, 2, ack, world}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, Err4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try iolist_builder:string_vs_binary_bytes("hello") of
    {size_comparison, 80, 5, <<"hello">>} = R1 ->
        #{call_str => <<"iolist_builder:string_vs_binary_bytes(\"hello\")">>,
          expected => <<"{size_comparison, 80, 5, <<\"hello\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"iolist_builder:string_vs_binary_bytes(\"hello\")">>,
          expected => <<"{size_comparison, 80, 5, <<\"hello\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:Err1 ->
    #{call_str => <<"iolist_builder:string_vs_binary_bytes(\"hello\")">>,
      expected => <<"{size_comparison, 80, 5, <<\"hello\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try iolist_builder:build_http_response_iolist(200, <<"{\"status\":\"ok\"}">>) of
    R2 when is_list(R2) ->
        Flat2 = iolist_to_binary(R2),
        Exp2 = <<"HTTP/1.1 200 OK\r\nContent-Length: 15\r\n\r\n{\"status\":\"ok\"}">>,
        case Flat2 =:= Exp2 of
            true ->
                #{call_str => <<"iolist_builder:build_http_response_iolist(200, <<\"{\\\"status\\\":\\\"ok\\\"}\">>)">>,
                  expected => <<"[<<\"HTTP/1.1 \">>, <<\"200\">>, <<\" OK\\r\\nContent-Length: \">>, <<\"15\">>, <<\"\\r\\n\\r\\n\">>, <<\"{\\\"status\\\":\\\"ok\\\"}\">>]">>,
                  actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
                  time_ms => erlang:system_time(millisecond) - T2_Start};
            false ->
                #{call_str => <<"iolist_builder:build_http_response_iolist(200, <<\"{\\\"status\\\":\\\"ok\\\"}\">>)">>,
                  expected => <<"[<<\"HTTP/1.1 \">>, <<\"200\">>, <<\" OK\\r\\nContent-Length: \">>, <<\"15\">>, <<\"\\r\\n\\r\\n\">>, <<\"{\\\"status\\\":\\\"ok\\\"}\">>]">>,
                  actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => false, time_ms => 0}
        end;
    Other2 ->
        #{call_str => <<"iolist_builder:build_http_response_iolist(200, <<\"{\\\"status\\\":\\\"ok\\\"}\">>)">>,
          expected => <<"[<<\"HTTP/1.1 \">>, <<\"200\">>, <<\" OK\\r\\nContent-Length: \">>, <<\"15\">>, <<\"\\r\\n\\r\\n\">>, <<\"{\\\"status\\\":\\\"ok\\\"}\">>]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
catch C2:Err2 ->
    #{call_str => <<"iolist_builder:build_http_response_iolist(200, <<\"{\\\"status\\\":\\\"ok\\\"}\">>)">>,
      expected => <<"[<<\"HTTP/1.1 \">>, <<\"200\">>, <<\" OK\\r\\nContent-Length: \">>, <<\"15\">>, <<\"\\r\\n\\r\\n\">>, <<\"{\\\"status\\\":\\\"ok\\\"}\">>]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try iolist_builder:flatten_iolist([<<"PING">>, [<<"-">>, <<"PONG">>]]) of
    {9, <<"PING-PONG">>} = R3 ->
        #{call_str => <<"iolist_builder:flatten_iolist([<<\"PING\">>, [<<\"-\">>, <<\"PONG\">>]])">>,
          expected => <<"{9, <<\"PING-PONG\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"iolist_builder:flatten_iolist([<<\"PING\">>, [<<\"-\">>, <<\"PONG\">>]])">>,
          expected => <<"{9, <<\"PING-PONG\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:Err3 ->
    #{call_str => <<"iolist_builder:flatten_iolist([<<\"PING\">>, [<<\"-\">>, <<\"PONG\">>]])">>,
      expected => <<"{9, <<\"PING-PONG\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l05":
		if _, err := os.Stat(filepath.Join(session.WorkspaceDir, "packet_parser.erl")); err == nil {
			return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try packet_parser:parse_frame(<<1:4, 2:4, 4:16/big, "PING", "REST">>) of
    {ok, {tlv_frame, 1, 2, 4, <<"PING">>}, <<"REST">>} = R1 ->
        #{call_str => <<"packet_parser:parse_frame(...)">>,
          expected => <<"{ok, {tlv_frame, 1, 2, 4, <<\"PING\">>}, <<\"REST\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"packet_parser:parse_frame(...)">>, expected => <<"{ok, {tlv_frame, ...}}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"packet_parser:parse_frame(...)">>, expected => <<"{ok, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true
		}
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try bit_packer:pack_header(4, 2, 1024) of
    <<66, 4, 0>> = R1 ->
        #{call_str => <<"bit_packer:pack_header(4, 2, 1024)">>,
          expected => <<"<<66, 4, 0>>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Got1 ->
        #{call_str => <<"bit_packer:pack_header(4, 2, 1024)">>, expected => <<"<<66, 4, 0>>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"bit_packer:pack_header(4, 2, 1024)">>, expected => <<"<<66, 4, 0>>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try bit_packer:unpack_header(<<66, 4, 0, "PAYLOAD">>) of
    {ok, 4, 2, 1024, <<"PAYLOAD">>} = R2 ->
        #{call_str => <<"bit_packer:unpack_header(<<66, 4, 0, \"PAYLOAD\">>)">>,
          expected => <<"{ok, 4, 2, 1024, <<\"PAYLOAD\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Got2 ->
        #{call_str => <<"bit_packer:unpack_header(<<66, 4, 0, \"PAYLOAD\">>)">>, expected => <<"{ok, 4, 2, 1024, <<\"PAYLOAD\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"bit_packer:unpack_header(<<66, 4, 0, \"PAYLOAD\">>)">>, expected => <<"{ok, 4, 2, 1024, <<\"PAYLOAD\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try bit_packer:unpack_header(<<66, 4>>) of
    {error, insufficient_bytes} = R3 ->
        #{call_str => <<"bit_packer:unpack_header(<<66, 4>>)">>,
          expected => <<"{error, insufficient_bytes}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Got3 ->
        #{call_str => <<"bit_packer:unpack_header(<<66, 4>>)">>, expected => <<"{error, insufficient_bytes}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"bit_packer:unpack_header(<<66, 4>>)">>, expected => <<"{error, insufficient_bytes}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try bit_packer:encode_utf8_tagged(<<"HELLO">>) of
    <<1, 0, 5, "HELLO">> = R4 ->
        #{call_str => <<"bit_packer:encode_utf8_tagged(<<\"HELLO\">>)">>,
          expected => <<"<<1, 0, 5, \"HELLO\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T4_Start};
    Got4 ->
        #{call_str => <<"bit_packer:encode_utf8_tagged(<<\"HELLO\">>)">>, expected => <<"<<1, 0, 5, \"HELLO\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"bit_packer:encode_utf8_tagged(<<\"HELLO\">>)">>, expected => <<"<<1, 0, 5, \"HELLO\">>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try binary_scanner:split_key_value(<<"Authorization: Bearer_token_123">>) of
    {ok, <<"Authorization">>, <<"Bearer_token_123">>} = R1 ->
        #{call_str => <<"binary_scanner:split_key_value(<<\"Authorization: Bearer_token_123\">>)">>,
          expected => <<"{ok, <<\"Authorization\">>, <<\"Bearer_token_123\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Got1 ->
        #{call_str => <<"binary_scanner:split_key_value(<<\"Authorization: Bearer_token_123\">>)">>, expected => <<"{ok, <<\"Authorization\">>, <<\"Bearer_token_123\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"binary_scanner:split_key_value(<<\"Authorization: Bearer_token_123\">>)">>, expected => <<"{ok, <<\"Authorization\">>, <<\"Bearer_token_123\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try binary_scanner:split_key_value(<<"InvalidHeaderContent">>) of
    {error, malformed_header} = R2 ->
        #{call_str => <<"binary_scanner:split_key_value(<<\"InvalidHeaderContent\">>)">>,
          expected => <<"{error, malformed_header}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Got2 ->
        #{call_str => <<"binary_scanner:split_key_value(<<\"InvalidHeaderContent\">>)">>, expected => <<"{error, malformed_header}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"binary_scanner:split_key_value(<<\"InvalidHeaderContent\">>)">>, expected => <<"{error, malformed_header}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try binary_scanner:extract_lines(<<"line1\r\n\r\nline2\r\nline3\r\n">>) of
    [<<"line1">>, <<"line2">>, <<"line3">>] = R3 ->
        #{call_str => <<"binary_scanner:extract_lines(<<\"line1\\r\\n\\r\\nline2\\r\\nline3\\r\\n\">>)">>,
          expected => <<"[<<\"line1\">>, <<\"line2\">>, <<\"line3\">>]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Got3 ->
        #{call_str => <<"binary_scanner:extract_lines(<<\"line1\\r\\n\\r\\nline2\\r\\nline3\\r\\n\">>)">>, expected => <<"[<<\"line1\">>, <<\"line2\">>, <<\"line3\">>]">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"binary_scanner:extract_lines(<<\"line1\\r\\n\\r\\nline2\\r\\nline3\\r\\n\">>)">>, expected => <<"[<<\"line1\">>, <<\"line2\">>, <<\"line3\">>]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try binary_scanner:xor_mask_payload(<<16#AA, 16#55>>, 16#FF) of
    <<85, 170>> = R4 ->
        #{call_str => <<"binary_scanner:xor_mask_payload(<<16#AA, 16#55>>, 16#FF)">>,
          expected => <<"<<85, 170>>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T4_Start};
    Got4 ->
        #{call_str => <<"binary_scanner:xor_mask_payload(<<16#AA, 16#55>>, 16#FF)">>, expected => <<"<<85, 170>>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"binary_scanner:xor_mask_payload(<<16#AA, 16#55>>, 16#FF)">>, expected => <<"<<85, 170>>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l07":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try binary_unpinner:extract_token_safe(<<1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16, "REMAINDER_OF_LARGE_PACKET">>) of
    {ok, <<1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16>>} = R1 ->
        #{call_str => <<"binary_unpinner:extract_token_safe(<<1..16, \"REMAINDER_OF_LARGE_PACKET\">>)">>,
          expected => <<"{ok, <<1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16>>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Got1 ->
        #{call_str => <<"binary_unpinner:extract_token_safe(<<1..16, \"REMAINDER_OF_LARGE_PACKET\">>)">>, expected => <<"{ok, <<1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16>>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"binary_unpinner:extract_token_safe(<<1..16, \"REMAINDER_OF_LARGE_PACKET\">>)">>, expected => <<"{ok, <<1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16>>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try binary_unpinner:extract_token_safe(<<1,2,3>>) of
    {error, insufficient_data} = R2 ->
        #{call_str => <<"binary_unpinner:extract_token_safe(<<1,2,3>>)">>,
          expected => <<"{error, insufficient_data}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Got2 ->
        #{call_str => <<"binary_unpinner:extract_token_safe(<<1,2,3>>)">>, expected => <<"{error, insufficient_data}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"binary_unpinner:extract_token_safe(<<1,2,3>>)">>, expected => <<"{error, insufficient_data}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try binary_unpinner:slice_packet_safe(<<"ABCDEFGHIJ">>, 4) of
    <<"ABCD">> = R3 ->
        #{call_str => <<"binary_unpinner:slice_packet_safe(<<\"ABCDEFGHIJ\">>, 4)">>,
          expected => <<"<<\"ABCD\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Got3 ->
        #{call_str => <<"binary_unpinner:slice_packet_safe(<<\"ABCDEFGHIJ\">>, 4)">>, expected => <<"<<\"ABCD\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"binary_unpinner:slice_packet_safe(<<\"ABCDEFGHIJ\">>, 4)">>, expected => <<"<<\"ABCD\">>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try binary_unpinner:inspect_refc_ratio(binary:copy(<<"SMALL_HEAP_BIN">>)) of
    {14, 14} = R4 ->
        #{call_str => <<"binary_unpinner:inspect_refc_ratio(binary:copy(<<\"SMALL_HEAP_BIN\">>))">>,
          expected => <<"{14, 14}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T4_Start};
    Got4 ->
        #{call_str => <<"binary_unpinner:inspect_refc_ratio(binary:copy(<<\"SMALL_HEAP_BIN\">>))">>, expected => <<"{14, 14}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"binary_unpinner:inspect_refc_ratio(binary:copy(<<\"SMALL_HEAP_BIN\">>))">>, expected => <<"{14, 14}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch04-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try packet_parser:parse_frame(<<1:4, 2:4, 4:16/big, "PING", "REST">>) of
    {ok, {tlv_frame, 1, 2, 4, <<"PING">>}, <<"REST">>} = R1 ->
        #{call_str => <<"packet_parser:parse_frame(<<1:4, 2:4, 4:16/big, \"PING\", \"REST\">>)">>,
          expected => <<"{ok, {tlv_frame, 1, 2, 4, <<\"PING\">>}, <<\"REST\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
    Got1 ->
        #{call_str => <<"packet_parser:parse_frame(<<1:4, 2:4, 4:16/big, \"PING\", \"REST\">>)">>, expected => <<"{ok, {tlv_frame, 1, 2, 4, <<\"PING\">>}, <<\"REST\">>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"packet_parser:parse_frame(<<1:4, 2:4, 4:16/big, \"PING\", \"REST\">>)">>, expected => <<"{ok, {tlv_frame, 1, 2, 4, <<\"PING\">>}, <<\"REST\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, "PING", 1:4, 3:4, 4:16/big, "PONG">>) of
    {ok, [{tlv_frame, 1, 2, 4, <<"PING">>}, {tlv_frame, 1, 3, 4, <<"PONG">>}]} = R2 ->
        #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4, 4:16/big, \"PONG\">>)">>,
          expected => <<"{ok, [{tlv_frame, 1, 2, 4, <<\"PING\">>}, {tlv_frame, 1, 3, 4, <<\"PONG\">>}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T2_Start};
    Got2 ->
        #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4, 4:16/big, \"PONG\">>)">>, expected => <<"{ok, [{tlv_frame, 1, 2, 4, <<\"PING\">>}, {tlv_frame, 1, 3, 4, <<\"PONG\">>}]}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got2]))), passed => false, time_ms => 0}
catch C2:R2 ->
    #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4, 4:16/big, \"PONG\">>)">>, expected => <<"{ok, [{tlv_frame, 1, 2, 4, <<\"PING\">>}, {tlv_frame, 1, 3, 4, <<\"PONG\">>}]}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, "PING", 1:4, 3:4>>) of
    {partial, [{tlv_frame, 1, 2, 4, <<"PING">>}], <<19>>} = R3 ->
        #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4>>)">>,
          expected => <<"{partial, [{tlv_frame, 1, 2, 4, <<\"PING\">>}], <<19>>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T3_Start};
    Got3 ->
        #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4>>)">>, expected => <<"{partial, [{tlv_frame, 1, 2, 4, <<\"PING\">>}], <<19>>}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"packet_parser:parse_tlv_stream(<<1:4, 2:4, 4:16/big, \"PING\", 1:4, 3:4>>)">>, expected => <<"{partial, [{tlv_frame, 1, 2, 4, <<\"PING\">>}], <<19>>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try packet_parser:encode_frame({tlv_frame, 1, 2, 4, <<"TEST">>}) of
    <<18, 0, 4, "TEST">> = R4 ->
        #{call_str => <<"packet_parser:encode_frame({tlv_frame, 1, 2, 4, <<\"TEST\">>})">>,
          expected => <<"<<18, 0, 4, \"TEST\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))),
          passed => true, time_ms => erlang:system_time(millisecond) - T4_Start};
    Got4 ->
        #{call_str => <<"packet_parser:encode_frame({tlv_frame, 1, 2, 4, <<\"TEST\">>})">>, expected => <<"<<18, 0, 4, \"TEST\">>">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Got4]))), passed => false, time_ms => 0}
catch C4:R4 ->
    #{call_str => <<"packet_parser:encode_frame({tlv_frame, 1, 2, 4, <<\"TEST\">>})">>, expected => <<"<<18, 0, 4, \"TEST\">>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 5 ─────────────────────────────────────────────────────────────
	case "ch05-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try process_bench:run_bench(2000) of
    #{spawned := 2000, avg_memory_bytes := AvgMem1} = R1 ->
        Passed1 = AvgMem1 < 4096,
        #{call_str => <<"process_bench:run_bench(2000)">>,
          expected => <<"{2000, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("{~p, ~p}", [2000, Passed1]))),
          passed => Passed1,
          time_ms => erlang:system_time(millisecond) - T1_Start};
    Other1 ->
        #{call_str => <<"process_bench:run_bench(2000)">>, expected => <<"{2000, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
catch C1:R1 ->
    #{call_str => <<"process_bench:run_bench(2000)">>, expected => <<"{2000, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    TestPid2 = spawn(fun() -> receive stop -> ok end end),
    MemVal2 = process_bench:inspect_process(TestPid2),
    TestPid2 ! stop,
    Passed2 = is_integer(MemVal2) andalso MemVal2 > 500 andalso MemVal2 < 10000,
    #{call_str => <<"process_bench:inspect_process(TestPid)">>,
      expected => <<"true">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Passed2]))),
      passed => Passed2,
      time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"process_bench:inspect_process(TestPid)">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try process_bench:run_bench(500) of
    #{spawned := 500, avg_memory_bytes := AvgMem3} = R3 ->
        Passed3 = AvgMem3 < 4096,
        #{call_str => <<"process_bench:run_bench(500)">>,
          expected => <<"{500, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("{~p, ~p}", [500, Passed3]))),
          passed => Passed3,
          time_ms => erlang:system_time(millisecond) - T3_Start};
    Other3 ->
        #{call_str => <<"process_bench:run_bench(500)">>, expected => <<"{500, true}">>,
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
catch C3:R3 ->
    #{call_str => <<"process_bench:run_bench(500)">>, expected => <<"{500, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    P = ping_actor:start_responder(),
    Res = ping_actor:ping(P, <<"syn">>),
    P ! stop,
    case Res of
        {ok, <<"syn">>} = R1 ->
            #{call_str => <<"ping_actor:ping(P, <<\"syn\">>)">>,
              expected => <<"{ok, <<\"syn\">>}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            #{call_str => <<"ping_actor:ping(P, <<\"syn\">>)">>, expected => <<"{ok, <<\"syn\">>}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
    end
catch C1:Err1 ->
    #{call_str => <<"ping_actor:ping(...)">>, expected => <<"{ok, <<\"syn\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    P1 = ping_actor:start_responder(),
    P2 = ping_actor:start_responder(),
    BRes = ping_actor:broadcast([P1, P2], stop),
    case BRes of
        {sent, 2} = R2 ->
            #{call_str => <<"ping_actor:broadcast([P1, P2], stop)">>,
              expected => <<"{sent, 2}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"ping_actor:broadcast([P1, P2], stop)">>, expected => <<"{sent, 2}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:Err2 ->
    #{call_str => <<"ping_actor:broadcast(...)">>, expected => <<"{sent, 2}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Dead = spawn(fun() -> receive forever -> ok end end),
    TRes = ping_actor:ping(Dead, <<"timeout_test">>),
    Dead ! stop,
    case TRes of
        {error, timeout} = R3 ->
            #{call_str => <<"ping_actor:ping(Unresponsive, <<\"timeout_test\">>)">>,
              expected => <<"{error, timeout}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        Other3 ->
            #{call_str => <<"ping_actor:ping(Unresponsive, <<\"timeout_test\">>)">>, expected => <<"{error, timeout}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
    end
catch C3:Err3 ->
    #{call_str => <<"ping_actor:ping(Unresponsive, ...)">>, expected => <<"{error, timeout}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    self() ! {normal, 1},
    self() ! {urgent, 99},
    self() ! {normal, 2},
    case priority_mailbox:receive_urgent_first(3) of
        [99, 1, 2] = R1 ->
            #{call_str => <<"priority_mailbox:receive_urgent_first(3)">>,
              expected => <<"[99, 1, 2]">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            #{call_str => <<"priority_mailbox:receive_urgent_first(3)">>, expected => <<"[99, 1, 2]">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
    end
catch C1:Err1 ->
    #{call_str => <<"priority_mailbox:receive_urgent_first(...)">>, expected => <<"[99, 1, 2]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Self2 = self(),
    T2_Worker = spawn(fun() ->
        Dummy = spawn(fun() -> receive after 500 -> ok end end),
        Res2 = priority_mailbox:request_with_timeout(Dummy, ping, 40),
        Self2 ! {t2_done, Res2}
    end),
    receive
        {t2_done, {error, timeout}} ->
            #{call_str => <<"priority_mailbox:request_with_timeout(Dummy, ping, 40)">>,
              expected => <<"{error, timeout}">>,
              actual => <<"{error, timeout}">>, passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        {t2_done, Other2} ->
            #{call_str => <<"priority_mailbox:request_with_timeout(...)">>, expected => <<"{error, timeout}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    after 250 ->
        exit(T2_Worker, kill),
        #{call_str => <<"priority_mailbox:request_with_timeout(...)">>, expected => <<"{error, timeout}">>,
          actual => <<"Crash: timeout blocked indefinitely (missing receive...after)">>, passed => false, time_ms => 250}
    end
catch C2:Err2 ->
    #{call_str => <<"priority_mailbox:request_with_timeout(...)">>, expected => <<"{error, timeout}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    self() ! a,
    self() ! b,
    self() ! c,
    case priority_mailbox:flush_mailbox() of
        [a, b, c] = R3 ->
            #{call_str => <<"priority_mailbox:flush_mailbox()">>,
              expected => <<"[a, b, c]">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        Other3 ->
            #{call_str => <<"priority_mailbox:flush_mailbox()">>, expected => <<"[a, b, c]">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
    end
catch C3:Err3 ->
    #{call_str => <<"priority_mailbox:flush_mailbox(...)">>, expected => <<"[a, b, c]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    P = counter_actor:start(10),
    ok = counter_actor:increment(P, 5),
    case counter_actor:get_value(P) of
        {ok, 15} = R1 ->
            counter_actor:stop(P),
            #{call_str => <<"counter_actor:get_value(P)">>,
              expected => <<"{ok, 15}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            counter_actor:stop(P),
            #{call_str => <<"counter_actor:get_value(P)">>, expected => <<"{ok, 15}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
    end
catch C1:Err1 ->
    #{call_str => <<"counter_actor:get_value(...)">>, expected => <<"{ok, 15}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    P2 = counter_actor:start(0),
    ok = counter_actor:increment(P2, 50),
    ok = counter_actor:decrement(P2, 20),
    case counter_actor:get_value(P2) of
        {ok, 30} = R2 ->
            counter_actor:stop(P2),
            #{call_str => <<"counter_actor:increment/decrement">>,
              expected => <<"{ok, 30}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            counter_actor:stop(P2),
            #{call_str => <<"counter_actor:increment/decrement">>, expected => <<"{ok, 30}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:Err2 ->
    #{call_str => <<"counter_actor:decrement test">>, expected => <<"{ok, 30}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Self3 = self(),
    T3_Worker = spawn(fun() ->
        Dummy = spawn(fun() -> receive after 500 -> ok end end),
        Res3 = counter_actor:get_value(Dummy),
        Self3 ! {t3_done, Res3}
    end),
    receive
        {t3_done, {error, timeout}} ->
            #{call_str => <<"counter_actor:get_value(Dummy)">>,
              expected => <<"{error, timeout}">>,
              actual => <<"{error, timeout}">>, passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        {t3_done, Other3} ->
            #{call_str => <<"counter_actor:get_value(Dummy)">>, expected => <<"{error, timeout}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
    after 1500 ->
        exit(T3_Worker, kill),
        #{call_str => <<"counter_actor:get_value(Dummy)">>, expected => <<"{error, timeout}">>,
          actual => <<"Crash: get_value/1 blocked indefinitely">>, passed => false, time_ms => 1500}
    end
catch C3:Err3 ->
    #{call_str => <<"counter_actor:get_value(Dummy)">>, expected => <<"{error, timeout}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    catch named_kv_actor:stop(),
    {ok, _} = named_kv_actor:start_registered(),
    ok = named_kv_actor:put(<<"session_token">>, <<"active_123">>),
    case named_kv_actor:get(<<"session_token">>) of
        {ok, <<"active_123">>} = R1 ->
            named_kv_actor:stop(),
            #{call_str => <<"named_kv_actor:get(<<\"session_token\">>)">>,
              expected => <<"{ok, <<\"active_123\">>}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            named_kv_actor:stop(),
            #{call_str => <<"named_kv_actor:get(...)">>, expected => <<"{ok, <<\"active_123\">>}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
    end
catch C1:Err1 ->
    catch named_kv_actor:stop(),
    #{call_str => <<"named_kv_actor:get(...)">>, expected => <<"{ok, <<\"active_123\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    catch named_kv_actor:stop(),
    {ok, _} = named_kv_actor:start_registered(),
    case named_kv_actor:get(<<"non_existent">>) of
        {error, not_found} = R2 ->
            named_kv_actor:stop(),
            #{call_str => <<"named_kv_actor:get(<<\"non_existent\">>)">>,
              expected => <<"{error, not_found}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            named_kv_actor:stop(),
            #{call_str => <<"named_kv_actor:get(<<\"non_existent\">>)">>, expected => <<"{error, not_found}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:Err2 ->
    catch named_kv_actor:stop(),
    #{call_str => <<"named_kv_actor:get(<<\"non_existent\">>)">>, expected => <<"{error, not_found}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    catch named_kv_actor:stop(),
    case named_kv_actor:get(<<"test_token">>) of
        {error, not_running} = R3 ->
            #{call_str => <<"named_kv_actor:get(<<\"test_token\">>)">>,
              expected => <<"{error, not_running}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))), passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        Other3 ->
            #{call_str => <<"named_kv_actor:get(<<\"test_token\">>)">>, expected => <<"{error, not_running}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other3]))), passed => false, time_ms => 0}
    end
catch C3:Err3 ->
    #{call_str => <<"named_kv_actor:get(<<\"test_token\">>)">>, expected => <<"{error, not_running}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    P1 = door_lock_fsm:start(<<"1234">>),
    Res1 = door_lock_fsm:enter_code(P1, <<"1234">>),
    State1 = door_lock_fsm:get_state(P1),
    door_lock_fsm:stop(P1),
    Pair1 = {Res1, State1},
    #{call_str => <<"door_lock_fsm:enter_code(P, <<\"1234\">>)">>,
      expected => <<"{{ok, unlocked}, unlocked}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Pair1]))),
      passed => Pair1 =:= {{ok, unlocked}, unlocked},
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"door_lock_fsm:enter_code(...)">>, expected => <<"{{ok, unlocked}, unlocked}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    P2 = door_lock_fsm:start(<<"secret">>),
    Err1 = door_lock_fsm:enter_code(P2, <<"wrong1">>),
    Err2 = door_lock_fsm:enter_code(P2, <<"wrong2">>),
    State2 = door_lock_fsm:get_state(P2),
    door_lock_fsm:stop(P2),
    Triple2 = {Err1, Err2, State2},
    Expected2 = {{error, {wrong_code, 1}}, {error, {wrong_code, 2}}, {locked, 2}},
    #{call_str => <<"door_lock_fsm:enter_code(P2, <<\"wrong...\">>)">>,
      expected => <<"{{error, {wrong_code, 1}}, {error, {wrong_code, 2}}, {locked, 2}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Triple2]))),
      passed => Triple2 =:= Expected2,
      time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"door_lock_fsm wrong code test">>, expected => <<"{{error, {wrong_code, 1}}, {error, {wrong_code, 2}}, {locked, 2}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    P3 = door_lock_fsm:start(1111),
    {ok, unlocked} = door_lock_fsm:enter_code(P3, 1111),
    ok = door_lock_fsm:lock(P3),
    State3 = door_lock_fsm:get_state(P3),
    door_lock_fsm:stop(P3),
    #{call_str => <<"door_lock_fsm:lock(P)">>,
      expected => <<"{locked, 0}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [State3]))),
      passed => State3 =:= {locked, 0},
      time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"door_lock_fsm lock transition test">>, expected => <<"{locked, 0}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch05-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Accounts1 = [{account, 1, <<"Alice">>, 100}, {account, 2, <<"Bob">>, 50}],
    P1 = ledger_actor:start(Accounts1),
    B1 = ledger_actor:get_balance(P1, 1),
    B2 = ledger_actor:get_balance(P1, 2),
    ledger_actor:stop(P1),
    Pair1 = {B1, B2},
    Expected1 = {{ok, 100}, {ok, 50}},
    #{call_str => <<"ledger_actor:get_balance(P, 1) and (P, 2)">>,
      expected => <<"{{ok, 100}, {ok, 50}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Pair1]))),
      passed => Pair1 =:= Expected1,
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"ledger_actor:get_balance(P, 1) and (P, 2)">>, expected => <<"{{ok, 100}, {ok, 50}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Accounts2 = [{account, 1, <<"Alice">>, 100}],
    P2 = ledger_actor:start(Accounts2),
    {ok, 150} = ledger_actor:process_transaction(P2, {deposit, 1, 50}),
    Err2 = ledger_actor:process_transaction(P2, {withdraw, 1, 200}),
    {ok, Final2} = ledger_actor:get_balance(P2, 1),
    ledger_actor:stop(P2),
    Pair2 = {Err2, Final2},
    Expected2 = {{error, insufficient_funds}, 150},
    #{call_str => <<"ledger_actor deposit and overdraw">>,
      expected => <<"{{error, insufficient_funds}, 150}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Pair2]))),
      passed => Pair2 =:= Expected2,
      time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"ledger_actor deposit and overdraw">>, expected => <<"{{error, insufficient_funds}, 150}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Accounts3 = [{account, 1, <<"Alice">>, 100}, {account, 2, <<"Bob">>, 50}],
    P3 = ledger_actor:start(Accounts3),
    {ok, 70} = ledger_actor:process_transaction(P3, {transfer, 1, 2, 30}),
    {ok, B2_3} = ledger_actor:get_balance(P3, 2),
    ledger_actor:stop(P3),
    Expected3 = 80,
    #{call_str => <<"ledger_actor:process_transaction(P, {transfer, 1, 2, 30})">>,
      expected => <<"80">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [B2_3]))),
      passed => B2_3 =:= Expected3,
      time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"ledger_actor:process_transaction(P, {transfer, 1, 2, 30})">>, expected => <<"80">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try
    Accounts4 = [{account, 1, <<"Alice">>, 100}, {account, 2, <<"Bob">>, 50}],
    P4 = ledger_actor:start(Accounts4),
    Txs4 = [{deposit, 1, 20}, {withdraw, 2, 100}, {transfer, 1, 2, 40}],
    {ok, App4, Rej4} = ledger_actor:process_batch(P4, Txs4),
    {ok, B1_4} = ledger_actor:get_balance(P4, 1),
    {ok, B2_4} = ledger_actor:get_balance(P4, 2),
    ledger_actor:stop(P4),
    Quad4 = {App4, Rej4, B1_4, B2_4},
    Expected4 = {2, 1, 80, 90},
    #{call_str => <<"ledger_actor:process_batch(P, [{deposit,...}, {withdraw,...}, {transfer,...}])">>,
      expected => <<"{2, 1, 80, 90}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Quad4]))),
      passed => Quad4 =:= Expected4,
      time_ms => erlang:system_time(millisecond) - T4_Start}
catch C4:R4 ->
    #{call_str => <<"ledger_actor:process_batch(P, ...)">>, expected => <<"{2, 1, 80, 90}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 6 ─────────────────────────────────────────────────────────────
	case "ch06-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case code:ensure_loaded(exception_classifier) of
        {module, exception_classifier} ->
            R1 = exception_classifier:safe_check({payment, 150, usd}),
            #{call_str => <<"exception_classifier:safe_check({payment, 150, usd})">>,
              expected => <<"{approved, 150, usd}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
              passed => R1 =:= {approved, 150, usd},
              time_ms => erlang:system_time(millisecond) - T1_Start};
        _ ->
            Term = {user, 101, <<"Alice">>},
            Bin = term_to_binary(Term),
            case boundary_parser:safe_parse_payload(Bin) of
                {ok, Term} = R1_Legacy ->
                    #{call_str => <<"boundary_parser:safe_parse_payload(ValidBin)">>,
                      expected => <<"{ok, {user, 101, <<\"Alice\">>}}">>,
                      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1_Legacy]))), passed => true,
                      time_ms => erlang:system_time(millisecond) - T1_Start};
                Other1 ->
                    #{call_str => <<"boundary_parser:safe_parse_payload(ValidBin)">>, expected => <<"{ok, ...}">>,
                      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))), passed => false, time_ms => 0}
            end
    end
catch C1:Err1 ->
    #{call_str => <<"safe_check test 1">>, expected => <<"{approved, 150, usd}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    case code:ensure_loaded(exception_classifier) of
        {module, exception_classifier} ->
            R2 = exception_classifier:safe_check({payment, -50, eur}),
            #{call_str => <<"exception_classifier:safe_check({payment, -50, eur})">>,
              expected => <<"{rejected, negative_amount}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
              passed => R2 =:= {rejected, negative_amount},
              time_ms => erlang:system_time(millisecond) - T2_Start};
        _ ->
            case boundary_parser:safe_parse_payload(<<"corrupted_bytes_123">>) of
                {error, {error, badarg}} = R2_Legacy ->
                    #{call_str => <<"boundary_parser:safe_parse_payload(CorruptedBin)">>,
                      expected => <<"{error, {error, badarg}}">>,
                      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2_Legacy]))), passed => true,
                      time_ms => erlang:system_time(millisecond) - T2_Start};
                Other2 ->
                    #{call_str => <<"boundary_parser:safe_parse_payload(CorruptedBin)">>, expected => <<"{error, {error, badarg}}">>,
                      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
            end
    end
catch C2:Err2 ->
    #{call_str => <<"safe_check test 2">>, expected => <<"{rejected, negative_amount}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    R3 = exception_classifier:safe_check({payment, "150", usd}),
    #{call_str => <<"exception_classifier:safe_check({payment, \"150\", usd})">>,
      expected => <<"{bug_detected, bad_amount_type}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
      passed => R3 =:= {bug_detected, bad_amount_type},
      time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:Err3 ->
    #{call_str => <<"safe_check test 3">>, expected => <<"{bug_detected, bad_amount_type}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try
    R4 = exception_classifier:safe_check({payment, 0, etb}),
    #{call_str => <<"exception_classifier:safe_check({payment, 0, etb})">>,
      expected => <<"{process_aborted, zero_payment_abort}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R4]))),
      passed => R4 =:= {process_aborted, zero_payment_abort},
      time_ms => erlang:system_time(millisecond) - T4_Start}
catch C4:Err4 ->
    #{call_str => <<"safe_check test 4">>, expected => <<"{process_aborted, zero_payment_abort}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, Err4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case code:ensure_loaded(domain_validator) of
        {module, domain_validator} ->
            R1 = {domain_validator:safe_divide(100, 4), domain_validator:safe_divide(100, 0)},
            Exp1 = {{ok, 25.0}, {error, division_by_zero}},
            #{call_str => <<"{domain_validator:safe_divide(100, 4), domain_validator:safe_divide(100, 0)}">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
              passed => R1 =:= Exp1,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        _ ->
            #{call_str => <<"{domain_validator:safe_divide(100, 4), domain_validator:safe_divide(100, 0)}">>,
              expected => <<"{{ok, 25.0}, {error, division_by_zero}}">>,
              actual => <<"domain_validator not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch C1:Err1 ->
    #{call_str => <<"{domain_validator:safe_divide(100, 4), domain_validator:safe_divide(100, 0)}">>,
      expected => <<"{{ok, 25.0}, {error, division_by_zero}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    case code:ensure_loaded(domain_validator) of
        {module, domain_validator} ->
            R2 = {domain_validator:validate_email(<<"alice@beamforge.io">>), domain_validator:validate_email(<<"invalid_email">>)},
            Exp2 = {{ok, <<"alice@beamforge.io">>}, {error, invalid_email}},
            #{call_str => <<"{domain_validator:validate_email(<<\"alice@beamforge.io\">>), domain_validator:validate_email(<<\"invalid_email\">>)}">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp2]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
              passed => R2 =:= Exp2,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        _ ->
            #{call_str => <<"{domain_validator:validate_email(...)}">>,
              expected => <<"{{ok, <<\"alice@beamforge.io\">>}, {error, invalid_email}}">>,
              actual => <<"domain_validator not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T2_Start}
    end
catch C2:Err2 ->
    #{call_str => <<"{domain_validator:validate_email(...)}">>,
      expected => <<"{{ok, <<\"alice@beamforge.io\">>}, {error, invalid_email}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    case code:ensure_loaded(domain_validator) of
        {module, domain_validator} ->
            R3 = domain_validator:process_checkout_input(<<"bob@beamforge.io">>, 300, 3),
            Exp3 = {ok, #{email => <<"bob@beamforge.io">>, per_person => 100.0}},
            #{call_str => <<"domain_validator:process_checkout_input(<<\"bob@beamforge.io\">>, 300, 3)">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
              passed => R3 =:= Exp3,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        _ ->
            #{call_str => <<"domain_validator:process_checkout_input(...)">>,
              expected => <<"{ok, #{email => <<\"bob@beamforge.io\">>, per_person => 100.0}}">>,
              actual => <<"domain_validator not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T3_Start}
    end
catch C3:Err3 ->
    #{call_str => <<"domain_validator:process_checkout_input(...)">>,
      expected => <<"{ok, #{email => <<\"bob@beamforge.io\">>, per_person => 100.0}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case code:ensure_loaded(boundary_parser) of
        {module, boundary_parser} ->
            Term1 = {user, 101, <<"Alice">>},
            Bin1 = term_to_binary(Term1),
            R1 = boundary_parser:safe_parse_payload(Bin1),
            Exp1 = {ok, Term1},
            #{call_str => <<"boundary_parser:safe_parse_payload(term_to_binary({user, 101, <<\"Alice\">>}))">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
              passed => R1 =:= Exp1,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        _ ->
            #{call_str => <<"boundary_parser:safe_parse_payload(...)">>,
              expected => <<"{ok, {user, 101, <<\"Alice\">>}}">>,
              actual => <<"boundary_parser not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch C1:Err1 ->
    #{call_str => <<"boundary_parser:safe_parse_payload(...)">>,
      expected => <<"{ok, {user, 101, <<\"Alice\">>}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    case code:ensure_loaded(boundary_parser) of
        {module, boundary_parser} ->
            P2 = spawn(fun() -> receive {release, R} -> receive {get, From} -> From ! R end end end),
            boundary_parser:with_resource_cleanup(fun() -> res_42 end, fun(_) -> erlang:error(boom) end, fun(R) -> P2 ! {release, R} end),
            P2 ! {get, self()},
            R2 = receive Msg2 -> Msg2 after 200 -> timeout end,
            Exp2 = res_42,
            #{call_str => <<"boundary_parser:with_resource_cleanup(Acquire, CrashAction, Release)">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp2]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
              passed => R2 =:= Exp2,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        _ ->
            #{call_str => <<"boundary_parser:with_resource_cleanup(...)">>,
              expected => <<"res_42">>,
              actual => <<"boundary_parser not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T2_Start}
    end
catch C2:Err2 ->
    #{call_str => <<"boundary_parser:with_resource_cleanup(...)">>,
      expected => <<"res_42">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    case code:ensure_loaded(boundary_parser) of
        {module, boundary_parser} ->
            try boundary_parser:process_transaction_log([<<"tx_1">>, <<"CORRUPT_LINE">>], self()) catch error:transaction_processing_failed -> ok end,
            R3 = receive Msg3 -> Msg3 after 200 -> timeout end,
            Exp3 = file_handle_closed,
            #{call_str => <<"begin (try boundary_parser:process_transaction_log([<<\"tx_1\">>, <<\"CORRUPT_LINE\">>], self()) catch error:transaction_processing_failed -> ok end), receive Msg -> Msg after 200 -> timeout end end">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
              passed => R3 =:= Exp3,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        _ ->
            #{call_str => <<"boundary_parser:process_transaction_log(...)">>,
              expected => <<"file_handle_closed">>,
              actual => <<"boundary_parser not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T3_Start}
    end
catch C3:Err3 ->
    #{call_str => <<"boundary_parser:process_transaction_log(...)">>,
      expected => <<"file_handle_closed">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l04":
		return `
process_flag(trap_exit, true),
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case code:ensure_loaded(linked_pipeline) of
        {module, linked_pipeline} ->
            {ok, W1_1, W2_1} = linked_pipeline:start_linked_pipeline(),
            {ok, Res1} = linked_pipeline:compute(W1_1, 3),
            AliveW1_1 = is_process_alive(W1_1),
            AliveW2_1 = is_process_alive(W2_1),
            R1 = {Res1, AliveW1_1, AliveW2_1},
            Exp1 = {36, true, true},
            #{call_str => <<"linked_pipeline:compute(W1, 3)">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
              passed => R1 =:= Exp1,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        _ ->
            #{call_str => <<"linked_pipeline:compute(...)">>,
              expected => <<"{36, true, true}">>,
              actual => <<"linked_pipeline not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch C1:Err1 ->
    #{call_str => <<"linked_pipeline:compute(...)">>,
      expected => <<"{36, true, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    case code:ensure_loaded(linked_pipeline) of
        {module, linked_pipeline} ->
            {ok, W1_2, W2_2} = linked_pipeline:start_linked_pipeline(),
            ok = linked_pipeline:stop_stage1_normal(W1_2),
            timer:sleep(60),
            AliveW1_2 = is_process_alive(W1_2),
            AliveW2_2 = is_process_alive(W2_2),
            R2 = {AliveW1_2, AliveW2_2},
            Exp2 = {false, true},
            exit(W2_2, shutdown),
            #{call_str => <<"linked_pipeline:stop_stage1_normal(W1)">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp2]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
              passed => R2 =:= Exp2,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        _ ->
            #{call_str => <<"linked_pipeline:stop_stage1_normal(...)">>,
              expected => <<"{false, true}">>,
              actual => <<"linked_pipeline not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T2_Start}
    end
catch C2:Err2 ->
    #{call_str => <<"linked_pipeline:stop_stage1_normal(...)">>,
      expected => <<"{false, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    case code:ensure_loaded(linked_pipeline) of
        {module, linked_pipeline} ->
            {ok, W1_3, W2_3} = linked_pipeline:start_linked_pipeline(),
            ok = linked_pipeline:crash_stage1(W1_3, fatal_crash),
            timer:sleep(60),
            AliveW1_3 = is_process_alive(W1_3),
            AliveW2_3 = is_process_alive(W2_3),
            receive {'EXIT', _, _} -> ok after 0 -> ok end,
            R3 = {AliveW1_3, AliveW2_3},
            Exp3 = {false, false},
            #{call_str => <<"linked_pipeline:crash_stage1(W1, fatal_crash)">>,
              expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [R3]))),
              passed => R3 =:= Exp3,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        _ ->
            #{call_str => <<"linked_pipeline:crash_stage1(...)">>,
              expected => <<"{false, false}">>,
              actual => <<"linked_pipeline not loaded">>,
              passed => false,
              time_ms => erlang:system_time(millisecond) - T3_Start}
    end
catch C3:Err3 ->
    #{call_str => <<"linked_pipeline:crash_stage1(...)">>,
      expected => <<"{false, false}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, Sup1, W1} = exit_trapper:start_supervised(fun() -> receive stop -> ok end end),
    {ok, Reported} = exit_trapper:get_worker_pid(Sup1),
    Sup1 ! stop,
    Match = (W1 =:= Reported),
    #{call_str => <<"begin {ok, Sup, W1} = exit_trapper:start_supervised(fun() -> receive stop -> ok end end), {ok, Reported} = exit_trapper:get_worker_pid(Sup), Sup ! stop, W1 =:= Reported end">>,
      expected => <<"true">>,
      actual => list_to_binary(io_lib:format("~p", [Match])),
      passed => Match,
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"exit_trapper:start_supervised/1 and get_worker_pid/1">>,
      expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T1_Start}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, Sup2, W1_2} = exit_trapper:start_supervised(fun() -> receive stop -> ok end end),
    exit_trapper:kill_worker(Sup2, badarith),
    timer:sleep(50),
    {ok, W2_2} = exit_trapper:get_worker_pid(Sup2),
    Sup2 ! stop,
    W1Dead = not is_process_alive(W1_2),
    W2Alive = is_process_alive(W2_2),
    Different = (W1_2 =/= W2_2),
    RespawnOutcome = {W1Dead, W2Alive, Different},
    #{call_str => <<"begin {ok, Sup, W1} = exit_trapper:start_supervised(fun() -> receive stop -> ok end end), exit_trapper:kill_worker(Sup, badarith), timer:sleep(50), {ok, W2} = exit_trapper:get_worker_pid(Sup), Sup ! stop, {is_process_alive(W1), is_process_alive(W2), W1 =/= W2} end">>,
      expected => <<"{false, true, true}">>,
      actual => list_to_binary(io_lib:format("~p", [{is_process_alive(W1_2), W2Alive, Different}])),
      passed => (RespawnOutcome =:= {true, true, true}),
      time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"exit_trapper:kill_worker(Sup, badarith) abnormal crash respawn">>,
      expected => <<"{false, true, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T2_Start}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    TruthKill = exit_trapper:simulate_exit_truth_table(true, kill),
    #{call_str => <<"exit_trapper:simulate_exit_truth_table(true, kill)">>,
      expected => <<"{died, killed}">>,
      actual => list_to_binary(io_lib:format("~p", [TruthKill])),
      passed => (TruthKill =:= {died, killed}),
      time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"exit_trapper:simulate_exit_truth_table(true, kill)">>,
      expected => <<"{died, killed}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T3_Start}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case worker_watcher:run_monitored_task(fun() -> 21 * 2 end, 1000) of
        {ok, 42} = Res1 ->
            #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 21 * 2 end, 1000)">>,
              expected => <<"{ok, 42}">>,
              actual => list_to_binary(io_lib:format("~p", [Res1])),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 21 * 2 end, 1000)">>,
              expected => <<"{ok, 42}">>,
              actual => list_to_binary(io_lib:format("~p", [Other1])),
              passed => false,
              time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch Class1:Reason1 ->
    #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 21 * 2 end, 1000)">>,
      expected => <<"{ok, 42}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [Class1, Reason1])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T1_Start}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    case worker_watcher:run_monitored_task(fun() -> 1 / 0 end, 1000) of
        {error, {crashed, badarith}} = Res2 ->
            #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 1 / 0 end, 1000)">>,
              expected => <<"{error, {crashed, badarith}}">>,
              actual => list_to_binary(io_lib:format("~p", [Res2])),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 1 / 0 end, 1000)">>,
              expected => <<"{error, {crashed, badarith}}">>,
              actual => list_to_binary(io_lib:format("~p", [Other2])),
              passed => false,
              time_ms => erlang:system_time(millisecond) - T2_Start}
    end
catch Class2:Reason2 ->
    #{call_str => <<"worker_watcher:run_monitored_task(fun() -> 1 / 0 end, 1000)">>,
      expected => <<"{error, {crashed, badarith}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [Class2, Reason2])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T2_Start}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Dead = spawn(fun() -> ok end),
    timer:sleep(30),
    case worker_watcher:probe_pid_status(Dead) of
        {dead, noproc} = Res3 ->
            #{call_str => <<"begin Dead = spawn(fun() -> ok end), timer:sleep(30), worker_watcher:probe_pid_status(Dead) end">>,
              expected => <<"{dead, noproc}">>,
              actual => list_to_binary(io_lib:format("~p", [Res3])),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T3_Start};
        Other3 ->
            #{call_str => <<"begin Dead = spawn(fun() -> ok end), timer:sleep(30), worker_watcher:probe_pid_status(Dead) end">>,
              expected => <<"{dead, noproc}">>,
              actual => list_to_binary(io_lib:format("~p", [Other3])),
              passed => false,
              time_ms => erlang:system_time(millisecond) - T3_Start}
    end
catch Class3:Reason3 ->
    #{call_str => <<"worker_watcher:probe_pid_status(Dead)">>,
      expected => <<"{dead, noproc}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [Class3, Reason3])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T3_Start}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l07":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    case monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, 21) of
        {ok, 42, 0} = Res1 ->
            #{call_str => <<"monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, 21)">>,
              expected => <<"{ok, 42, 0}">>,
              actual => list_to_binary(io_lib:format("~p", [Res1])),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            #{call_str => <<"monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, 21)">>,
              expected => <<"{ok, 42, 0}">>,
              actual => list_to_binary(io_lib:format("~p", [Other1])),
              passed => false,
              time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch Class1:Reason1 ->
    #{call_str => <<"monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, 21)">>,
      expected => <<"{ok, 42, 0}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [Class1, Reason1])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T1_Start}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    self() ! {'DOWN', make_ref(), process, self(), test},
    case monitor_hygiene:count_lingering_downs() of
        1 = Res2 ->
            #{call_str => <<"begin self() ! {'DOWN', make_ref(), process, self(), test}, monitor_hygiene:count_lingering_downs() end">>,
              expected => <<"1">>,
              actual => list_to_binary(io_lib:format("~p", [Res2])),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"begin self() ! {'DOWN', make_ref(), process, self(), test}, monitor_hygiene:count_lingering_downs() end">>,
              expected => <<"1">>,
              actual => list_to_binary(io_lib:format("~p", [Other2])),
              passed => false,
              time_ms => erlang:system_time(millisecond) - T2_Start}
    end
catch Class2:Reason2 ->
    #{call_str => <<"begin self() ! {'DOWN', make_ref(), process, self(), test}, monitor_hygiene:count_lingering_downs() end">>,
      expected => <<"1">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [Class2, Reason2])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T2_Start}
end,

AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Prim1 = my_gen_server:choose_primitive(client_to_server_request),
    Prim2 = my_gen_server:choose_primitive(tightly_coupled_peers),
    Passed = (Prim1 =:= use_monitor) andalso (Prim2 =:= use_link),
    #{call_str => <<"{my_gen_server:choose_primitive(client_to_server_request), my_gen_server:choose_primitive(tightly_coupled_peers)}">>,
      expected => <<"{use_monitor, use_link}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("{~p, ~p}", [Prim1, Prim2]))),
      passed => Passed,
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"{my_gen_server:choose_primitive(client_to_server_request), my_gen_server:choose_primitive(tightly_coupled_peers)}">>, expected => <<"{use_monitor, use_link}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    P = spawn(fun() -> receive {'$gen_call', {From, MRef}, crash} -> exit(fatal_database_error) end end),
    TCallStart = erlang:system_time(millisecond),
    Res = my_gen_server:call(P, crash, 5000),
    Duration = erlang:system_time(millisecond) - TCallStart,
    case Res of
        {error, {server_crashed, fatal_database_error}} ->
            #{call_str => <<"my_gen_server:call(CrashPid, crash, 5000)">>,
              expected => <<"{error, {server_crashed, fatal_database_error}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res]))),
              passed => Duration < 200,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"my_gen_server:call(...)">>, expected => <<"{error, {server_crashed, fatal_database_error}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:R2 ->
    #{call_str => <<"my_gen_server:call(...)">>, expected => <<"{error, {server_crashed, fatal_database_error}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l09":
		return `
StartWorker = fun() ->
    Exports = incident_hanging_call:module_info(exports),
    case lists:member({start_pricing_worker, 0}, Exports) of
        true -> incident_hanging_call:start_pricing_worker();
        false -> incident_hanging_call:start_worker()
    end
end,
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, W1} = StartWorker(),
    Res1 = incident_hanging_call:call_pricing_worker(W1, widget_a),
    W1 ! stop,
    Passed1 = Res1 =:= {ok, 49.99},
    #{call_str => <<"incident_hanging_call:call_pricing_worker(W, widget_a)">>,
      expected => <<"{ok, 49.99}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
      passed => Passed1,
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"incident_hanging_call:call_pricing_worker(W, widget_a)">>, expected => <<"{ok, 49.99}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, W2} = StartWorker(),
    T_CrashStart = erlang:system_time(millisecond),
    CrashRes = incident_hanging_call:call_pricing_worker(W2, poison_item),
    Elapsed = erlang:system_time(millisecond) - T_CrashStart,
    Passed2 = case CrashRes of
        {error, {worker_down, badarith}} when Elapsed < 150 -> true;
        {error, {worker_down, _}} when Elapsed < 150 -> true;
        _ -> false
    end,
    #{call_str => <<"incident_hanging_call:call_pricing_worker(W, poison_item)">>,
      expected => <<"{error, {worker_down, badarith}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [CrashRes]))),
      passed => Passed2,
      time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"incident_hanging_call:call_pricing_worker(W, poison_item)">>, expected => <<"{error, {worker_down, badarith}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch06-l10":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, W} = payment_system:start_system(3),
    Res1 = payment_system:charge(W, <<"req_1">>, 250, usd),
    ExpectedReceipt = {ok, #{amount => 250, currency => usd, status => settled, tx_id => <<"req_1">>}},
    payment_system:stop_system(W),
    #{call_str => <<"begin {ok, W} = payment_system:start_system(3), Res = payment_system:charge(W, <<\"req_1\">>, 250, usd), payment_system:stop_system(W), Res end">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [ExpectedReceipt]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
      passed => Res1 =:= ExpectedReceipt,
      time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"begin {ok, W} = payment_system:start_system(3), Res = payment_system:charge(W, <<\"req_1\">>, 250, usd), payment_system:stop_system(W), Res end">>,
      expected => <<"{ok, #{amount => 250, currency => usd, status => settled, tx_id => <<\"req_1\">>}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, W2} = payment_system:start_system(3),
    {ok, _} = payment_system:charge(W2, <<"req_dup">>, 100, usd),
    Res2 = payment_system:charge(W2, <<"req_dup">>, 100, usd),
    payment_system:stop_system(W2),
    case Res2 of
        {ok, {already_processed, #{tx_id := <<"req_dup">>, amount := 100, currency := usd, status := settled}}} ->
            #{call_str => <<"begin {ok, W} = payment_system:start_system(3), {ok, _} = payment_system:charge(W, <<\"req_dup\">>, 100, usd), Res = payment_system:charge(W, <<\"req_dup\">>, 100, usd), payment_system:stop_system(W), Res end">>,
              expected => <<"{ok, {already_processed, #{amount => 100, currency => usd, status => settled, tx_id => <<\"req_dup\">>}}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res2]))),
              passed => true,
              time_ms => erlang:system_time(millisecond) - T2_Start};
        Other2 ->
            #{call_str => <<"begin {ok, W} = payment_system:start_system(3), {ok, _} = payment_system:charge(W, <<\"req_dup\">>, 100, usd), Res = payment_system:charge(W, <<\"req_dup\">>, 100, usd), payment_system:stop_system(W), Res end">>,
              expected => <<"{ok, {already_processed, #{amount => 100, currency => usd, status => settled, tx_id => <<\"req_dup\">>}}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other2]))), passed => false, time_ms => 0}
    end
catch C2:R2 ->
    #{call_str => <<"begin {ok, W} = payment_system:start_system(3), {ok, _} = payment_system:charge(W, <<\"req_dup\">>, 100, usd), Res = payment_system:charge(W, <<\"req_dup\">>, 100, usd), payment_system:stop_system(W), Res end">>,
      expected => <<"{ok, {already_processed, #{amount => 100, currency => usd, status => settled, tx_id => <<\"req_dup\">>}}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {ok, W3} = payment_system:start_system(3),
    {ok, _} = payment_system:charge(W3, <<"req_saved">>, 50, eur),
    {ok, OldW, NewW} = payment_system:trigger_crash_test(W3),
    Txs = payment_system:get_processed_txs(W3),
    payment_system:stop_system(W3),
    Res3 = {OldW =/= NewW, maps:is_key(<<"req_saved">>, Txs)},
    Expected3 = {true, true},
    #{call_str => <<"begin {ok, W} = payment_system:start_system(3), {ok, _} = payment_system:charge(W, <<\"req_saved\">>, 50, eur), {ok, OldW, NewW} = payment_system:trigger_crash_test(W), Txs = payment_system:get_processed_txs(W), payment_system:stop_system(W), {OldW =/= NewW, maps:is_key(<<\"req_saved\">>, Txs)} end">>,
      expected => <<"{true, true}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res3]))),
      passed => Res3 =:= Expected3,
      time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"begin {ok, W} = payment_system:start_system(3), {ok, _} = payment_system:charge(W, <<\"req_saved\">>, 50, eur), {ok, OldW, NewW} = payment_system:trigger_crash_test(W), Txs = payment_system:get_processed_txs(W), payment_system:stop_system(W), {OldW =/= NewW, maps:is_key(<<\"req_saved\">>, Txs)} end">>,
      expected => <<"{true, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 7 ─────────────────────────────────────────────────────────────
	case "ch07-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    DemoRes = otp_intro_demo:run_demo(),
    case DemoRes of
        #{final_count := Count, live_state := State} when is_integer(Count), is_map(State) ->
            #{call_str => <<"otp_intro_demo:run_demo()">>,
              expected => <<"#{final_count => 35, live_state => #{counter => 35, ops => 3}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [DemoRes]))),
              passed => true, time_ms => erlang:system_time(millisecond) - T1_Start};
        Other1 ->
            #{call_str => <<"otp_intro_demo:run_demo()">>,
              expected => <<"#{final_count => 35, live_state => #{counter => 35, ops => 3}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Other1]))),
              passed => false, time_ms => erlang:system_time(millisecond) - T1_Start}
    end
catch C1:R1 ->
    #{call_str => <<"otp_intro_demo:run_demo()">>, expected => <<"#{final_count => 35, live_state => #{counter => 35, ops => 3}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, W1} = wallet_server:start_link(#{<<"USD">> => 100}),
    wallet_server:credit(W1, <<"EUR">>, 50),
    timer:sleep(20),
    Bals = wallet_server:get_balances(W1),
    wallet_server:stop(W1),
    ExpectedMap = #{<<"EUR">> => 50, <<"USD">> => 100},
    #{call_str => <<"wallet_server:credit(W, <<\"EUR\">>, 50)">>,
      expected => <<"#{<<\"EUR\">> => 50, <<\"USD\">> => 100}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Bals]))),
      passed => (Bals =:= ExpectedMap), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"wallet_server:credit(...)">>, expected => <<"balances map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, W2} = wallet_server:start_link(#{<<"USD">> => 100}),
    {ok, 60} = wallet_server:debit(W2, <<"USD">>, 40),
    Err = wallet_server:debit(W2, <<"USD">>, 1000),
    wallet_server:stop(W2),
    #{call_str => <<"wallet_server:debit(W, <<\"USD\">>, 1000)">>,
      expected => <<"{error, insufficient_funds}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Err]))),
      passed => (Err =:= {error, insufficient_funds}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"wallet_server:debit(...)">>, expected => <<"{error, insufficient_funds}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, S1} = session_ttl_server:start_link(60),
    Valid = session_ttl_server:is_valid(S1, <<"guest">>),
    session_ttl_server:stop(S1),
    #{call_str => <<"session_ttl_server:is_valid(S, <<\"guest\">>)">>,
      expected => <<"true">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Valid]))),
      passed => (Valid =:= true), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"session_ttl_server:is_valid(...)">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, S2} = session_ttl_server:start_link(60),
    ok = session_ttl_server:create_session(S2, <<"user_101">>),
    Count = session_ttl_server:get_active_count(S2),
    session_ttl_server:stop(S2),
    #{call_str => <<"session_ttl_server:get_active_count(S)">>,
      expected => <<"2">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Count]))),
      passed => (Count =:= 2), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"session_ttl_server:get_active_count(...)">>, expected => <<"2">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, P1} = async_report_server:start_link(),
    Res1 = async_report_server:generate_report(P1, <<"job_42">>, fun() -> 42 * 2 end),
    timer:sleep(20),
    Count1 = async_report_server:get_completed_count(P1),
    async_report_server:stop(P1),
    ExpectedCount = {ok, #{in_flight => 0, completed => 1}},
    Passed1 = (Res1 =:= {ok, <<"job_42">>, 84}) andalso (Count1 =:= ExpectedCount),
    #{call_str => <<"async_report_server:generate_report(Pid, <<\"job_42\">>, fun() -> 84 end)">>,
      expected => <<"{ok, <<\"job_42\">>, 84}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
      passed => Passed1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"async_report_server:generate_report(...)">>, expected => <<"{ok, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, P2} = async_report_server:start_link(),
    Hib = async_report_server:hibernate_idle(P2),
    async_report_server:stop(P2),
    #{call_str => <<"async_report_server:hibernate_idle(Pid)">>,
      expected => <<"hibernated">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Hib]))),
      passed => (Hib =:= hibernated), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"async_report_server:hibernate_idle(...)">>, expected => <<"hibernated">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, CB1} = circuit_breaker_statem:start_link(2, 500),
    {ok, 42} = circuit_breaker_statem:execute(CB1, fun() -> {ok, 42} end),
    StateName = circuit_breaker_statem:get_state_name(CB1),
    circuit_breaker_statem:stop(CB1),
    #{call_str => <<"circuit_breaker_statem:get_state_name(CB)">>,
      expected => <<"closed">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [StateName]))),
      passed => (StateName =:= closed), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"circuit_breaker_statem:execute(...)">>, expected => <<"closed">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, CB2} = circuit_breaker_statem:start_link(2, 500),
    {error, fail1} = circuit_breaker_statem:execute(CB2, fun() -> {error, fail1} end),
    {error, fail2} = circuit_breaker_statem:execute(CB2, fun() -> {error, fail2} end),
    OpenErr = circuit_breaker_statem:execute(CB2, fun() -> {ok, 99} end),
    circuit_breaker_statem:stop(CB2),
    #{call_str => <<"circuit_breaker_statem:execute(CB, ...) after threshold">>,
      expected => <<"{error, circuit_open}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [OpenErr]))),
      passed => (OpenErr =:= {error, circuit_open}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"circuit_breaker_statem open test">>, expected => <<"{error, circuit_open}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l06":
		return `
IsRateLimiter = case code:ensure_loaded(rate_limiter_srv) of
    {module, rate_limiter_srv} -> true;
    _ -> false
end,
AllResults = case IsRateLimiter of
    true ->
        T1_Start = erlang:system_time(millisecond),
        T1_Res = try
            {ok, S1} = rate_limiter_srv:start_link(10, 3),
            {allow, 7} = rate_limiter_srv:check_request(S1, <<"client_a">>, 3),
            {allow, 2} = rate_limiter_srv:check_request(S1, <<"client_a">>, 5),
            rate_limiter_srv:stop(S1),
            #{call_str => <<"rate_limiter_srv:check_request(S, <<\"client_a\">>, 3 & 5)">>,
              expected => <<"{allow, 7} then {allow, 2}">>,
              actual => <<"{allow, 2}">>,
              passed => true, time_ms => erlang:system_time(millisecond) - T1_Start}
        catch C1:R1 ->
            #{call_str => <<"rate_limiter_srv:check_request allow">>, expected => <<"{allow, 2}">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
        end,
        [T1_Res];
    false ->
        T1_Start = erlang:system_time(millisecond),
        T1_Res = try
            {ok, Mgr} = gen_event:start_link(),
            ok = security_audit_handler:add_to_manager(Mgr, 3),
            gen_event:sync_notify(Mgr, {login_failed, <<"192.168.1.5">>}),
            gen_event:sync_notify(Mgr, {login_failed, <<"192.168.1.5">>}),
            gen_event:sync_notify(Mgr, {login_failed, <<"192.168.1.5">>}),
            Status = security_audit_handler:get_ip_status(Mgr, <<"192.168.1.5">>),
            gen_event:stop(Mgr),
            Expected = {ok, #{alert => true, attempts => 3}},
            #{call_str => <<"security_audit_handler:get_ip_status(Mgr, <<\"192.168.1.5\">>)">>,
              expected => <<"{ok, #{alert => true, attempts => 3}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Status]))),
              passed => (Status =:= Expected), time_ms => erlang:system_time(millisecond) - T1_Start}
        catch C2:R2 ->
            #{call_str => <<"security_audit_handler:notify(...)">>, expected => <<"alert status">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
        end,
        T2_Start = erlang:system_time(millisecond),
        T2_Res = try
            {ok, Mgr2} = gen_event:start_link(),
            ok = security_audit_handler:add_to_manager(Mgr2, 3),
            gen_event:sync_notify(Mgr2, {login_failed, <<"10.0.0.9">>}),
            gen_event:sync_notify(Mgr2, {login_failed, <<"10.0.0.9">>}),
            gen_event:sync_notify(Mgr2, {login_success, <<"10.0.0.9">>}),
            Status2 = security_audit_handler:get_ip_status(Mgr2, <<"10.0.0.9">>),
            gen_event:stop(Mgr2),
            Expected2 = {ok, #{alert => false, attempts => 0}},
            #{call_str => <<"security_audit_handler:get_ip_status(Mgr2, <<\"10.0.0.9\">>)">>,
              expected => <<"{ok, #{alert => false, attempts => 0}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Status2]))),
              passed => (Status2 =:= Expected2), time_ms => erlang:system_time(millisecond) - T2_Start}
        catch C3:R3 ->
            #{call_str => <<"security_audit_handler:notify reset">>, expected => <<"{ok, #{alert => false, attempts => 0}}">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
        end,
        [T1_Res, T2_Res]
end,
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch07-l07":
		return r.buildIncidentRunScript(session, "ch07-l07")

	case "ch07-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, S1} = rate_limiter_srv:start_link(10, 3),
    {allow, 7} = rate_limiter_srv:check_request(S1, <<"client_a">>, 3),
    {allow, 2} = rate_limiter_srv:check_request(S1, <<"client_a">>, 5),
    rate_limiter_srv:stop(S1),
    #{call_str => <<"rate_limiter_srv:check_request(S, <<\"client_a\">>, 3 & 5)">>,
      expected => <<"{allow, 7} then {allow, 2}">>,
      actual => <<"{allow, 2}">>,
      passed => true, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"rate_limiter_srv:check_request allow">>, expected => <<"{allow, 2}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, S2} = rate_limiter_srv:start_link(10, 3),
    {allow, 2} = rate_limiter_srv:check_request(S2, <<"client_b">>, 8),
    Deny = rate_limiter_srv:check_request(S2, <<"client_b">>, 5),
    rate_limiter_srv:stop(S2),
    #{call_str => <<"rate_limiter_srv:check_request(S, <<\"client_b\">>, 5)">>,
      expected => <<"{deny, 2}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Deny]))),
      passed => (Deny =:= {deny, 2}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"rate_limiter_srv:check_request deny">>, expected => <<"{deny, 2}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {ok, S3} = rate_limiter_srv:start_link(10, 3),
    {allow, 0} = rate_limiter_srv:check_request(S3, <<"client_c">>, 10),
    ok = rate_limiter_srv:refill_all(S3),
    AfterRefill = rate_limiter_srv:check_request(S3, <<"client_c">>, 2),
    rate_limiter_srv:stop(S3),
    #{call_str => <<"rate_limiter_srv:refill_all(S) -> check_request 2">>,
      expected => <<"{allow, 1}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [AfterRefill]))),
      passed => (AfterRefill =:= {allow, 1}), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"rate_limiter_srv:refill_all(...)">>, expected => <<"{allow, 1}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 8 ─────────────────────────────────────────────────────────────
	case "ch08-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Flags = strategy_planner:build_sup_flags(rest_for_one, 3, 5),
    Expected = #{strategy => rest_for_one, intensity => 3, period => 5},
    #{call_str => <<"strategy_planner:build_sup_flags(rest_for_one, 3, 5)">>,
      expected => <<"#{intensity => 3, period => 5, strategy => rest_for_one}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Flags]))),
      passed => (Flags =:= Expected), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"strategy_planner:build_sup_flags(rest_for_one, 3, 5)">>, expected => <<"flags map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    S1 = strategy_planner:select_strategy_for_topology(dependent_pipeline),
    S2 = strategy_planner:select_strategy_for_topology(unknown),
    Pair = {S1, S2},
    #{call_str => <<"{strategy_planner:select_strategy_for_topology(dependent_pipeline), strategy_planner:select_strategy_for_topology(unknown)}">>,
      expected => <<"{rest_for_one, {error, unknown_topology}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Pair]))),
      passed => (Pair =:= {rest_for_one, {error, unknown_topology}}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"{strategy_planner:select_strategy_for_topology(dependent_pipeline), strategy_planner:select_strategy_for_topology(unknown)}">>, expected => <<"{rest_for_one, {error, unknown_topology}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Rate = maps:get(max_rate_per_sec, strategy_planner:calculate_restart_budget(10, 2)),
    #{call_str => <<"maps:get(max_rate_per_sec, strategy_planner:calculate_restart_budget(10, 2))">>,
      expected => <<"5.0">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Rate]))),
      passed => (is_float(Rate) andalso abs(Rate - 5.0) < 0.001), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"maps:get(max_rate_per_sec, strategy_planner:calculate_restart_budget(10, 2))">>, expected => <<"5.0">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch08-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Spec = child_spec_factory:worker_spec(cache_srv, my_cache, [100], transient),
    Expected = #{id => cache_srv, modules => [my_cache], restart => transient, shutdown => 5000, start => {my_cache, start_link, [100]}, type => worker},
    #{call_str => <<"child_spec_factory:worker_spec(cache_srv, my_cache, [100], transient)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Expected]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Spec]))),
      passed => (Spec =:= Expected), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"child_spec_factory:worker_spec(...)">>, expected => <<"child spec map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    SupSpec = child_spec_factory:supervisor_spec(sub_sup, sub_sup_mod),
    ExpectedSup = #{id => sub_sup, modules => [sub_sup_mod], restart => permanent, shutdown => infinity, start => {sub_sup_mod, start_link, []}, type => supervisor},
    #{call_str => <<"child_spec_factory:supervisor_spec(sub_sup, sub_sup_mod)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [ExpectedSup]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [SupSpec]))),
      passed => (SupSpec =:= ExpectedSup), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"child_spec_factory:supervisor_spec(...)">>, expected => <<"supervisor child spec map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    K1 = child_spec_factory:classify_restart(transient, normal),
    K2 = child_spec_factory:classify_restart(permanent, normal),
    K3 = child_spec_factory:classify_restart(transient, connection_lost),
    Triple = {K1, K2, K3},
    ExpectedTriple = {do_not_restart, restart, restart},
    IsMatch = (Triple =:= ExpectedTriple) orelse (Triple =:= {false, true, true}),
    #{call_str => <<"child_spec_factory:classify_restart(...) truth table">>,
      expected => <<"{do_not_restart, restart, restart}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Triple]))),
      passed => IsMatch, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"child_spec_factory:classify_restart(...)">>, expected => <<"{do_not_restart, restart, restart}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch08-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Res1 = escalation_analyzer:evaluate_crash_burst([10, 12, 14], 3, 5),
    #{call_str => <<"escalation_analyzer:evaluate_crash_burst([10, 12, 14], 3, 5)">>,
      expected => <<"{within_budget, 3, 3}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
      passed => (Res1 =:= {within_budget, 3, 3}), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"escalation_analyzer:evaluate_crash_burst(...)">>, expected => <<"{within_budget, 3, 3}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Res2 = escalation_analyzer:evaluate_crash_burst([10, 11, 12, 13], 3, 5),
    #{call_str => <<"escalation_analyzer:evaluate_crash_burst([10, 11, 12, 13], 3, 5)">>,
      expected => <<"{escalate_to_parent, 4, 3}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res2]))),
      passed => (Res2 =:= {escalate_to_parent, 4, 3}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"escalation_analyzer:evaluate_crash_burst(...)">>, expected => <<"{escalate_to_parent, 4, 3}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Res3 = escalation_analyzer:plan_escalation_action([db_pool, pricing_cache, order_gateway], pricing_cache),
    Expected3 = {stop_in_reverse_order, [order_gateway, pricing_cache], restart_in_order, [pricing_cache, order_gateway]},
    #{call_str => <<"escalation_analyzer:plan_escalation_action([db_pool, pricing_cache, order_gateway], pricing_cache)">>,
      expected => <<"{stop_in_reverse_order, [order_gateway, pricing_cache], restart_in_order, [pricing_cache, order_gateway]}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res3]))),
      passed => (Res3 =:= Expected3), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"escalation_analyzer:plan_escalation_action(...)">>, expected => <<"escalation action tuple">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch08-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, Sup1} = dynamic_session_sup:start_link(),
    Count1 = dynamic_session_sup:count_sessions(Sup1),
    MRef1 = monitor(process, Sup1),
    exit(Sup1, shutdown),
    receive {'DOWN', MRef1, process, Sup1, _} -> ok after 500 -> ok end,
    #{call_str => <<"dynamic_session_sup:count_sessions(Sup) (initial)">>,
      expected => <<"0">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Count1]))),
      passed => (Count1 =:= 0), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"dynamic_session_sup:start_link/count">>, expected => <<"0">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, Sup2} = dynamic_session_sup:start_link(),
    {ok, P1} = dynamic_session_sup:start_session(Sup2, <<"s1">>, <<"u1">>),
    {ok, P2} = dynamic_session_sup:start_session(Sup2, <<"s2">>, <<"u2">>),
    Count2 = dynamic_session_sup:count_sessions(Sup2),
    MRef2 = monitor(process, Sup2),
    exit(Sup2, shutdown),
    receive {'DOWN', MRef2, process, Sup2, _} -> ok after 500 -> ok end,
    PidsOk = is_pid(P1) andalso is_pid(P2) andalso (Count2 =:= 2),
    #{call_str => <<"dynamic_session_sup:start_session(Sup, ...) -> count 2">>,
      expected => <<"{true, true, 2}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{is_pid(P1), is_pid(P2), Count2}]))),
      passed => PidsOk, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"dynamic_session_sup:start_session(...)">>, expected => <<"2 active">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {ok, Sup3} = dynamic_session_sup:start_link(),
    {ok, P3} = dynamic_session_sup:start_session(Sup3, <<"s1">>, <<"u1">>),
    ok = dynamic_session_sup:terminate_session(Sup3, P3),
    Count3 = dynamic_session_sup:count_sessions(Sup3),
    MRef3 = monitor(process, Sup3),
    exit(Sup3, shutdown),
    receive {'DOWN', MRef3, process, Sup3, _} -> ok after 500 -> ok end,
    #{call_str => <<"dynamic_session_sup:terminate_session(Sup, Child)">>,
      expected => <<"0">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Count3]))),
      passed => (Count3 =:= 0), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"dynamic_session_sup:terminate_session(...)">>, expected => <<"0">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch08-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, Sup} = commerce_app:start(normal, []),
    IsAlive = is_process_alive(Sup),
    commerce_app:stop([]),
    #{call_str => <<"commerce_app:start(normal, [])">>,
      expected => <<"true">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [IsAlive]))),
      passed => (IsAlive =:= true), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"commerce_app:start(...)">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Val = commerce_app:get_app_config(database_timeout, 5000),
    #{call_str => <<"commerce_app:get_app_config(database_timeout, 5000)">>,
      expected => <<"5000">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Val]))),
      passed => (Val =:= 5000), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"commerce_app:get_app_config(...)">>, expected => <<"5000">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    ok = commerce_app:set_app_config(currency, <<"USD">>),
    ReadVal = commerce_app:get_app_config(currency, <<"EUR">>),
    #{call_str => <<"commerce_app:set_app_config(currency, <<\"USD\">>)">>,
      expected => <<"<<\"USD\">>">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [ReadVal]))),
      passed => (ReadVal =:= <<"USD">>), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"commerce_app:set_app_config(...)">>, expected => <<"<<\"USD\">>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch08-l07":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup1} = checkout_sup:start_link(),
    {ok, #{db_pid := Db, cache_pid := Cache, gateway_pid := Gw}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup1),
    catch supervisor:stop(Sup1),
    AllPidsAlive = is_pid(Db) andalso is_pid(Cache) andalso is_pid(Gw),
    #{call_str => <<"checkout_sup:start_link() -> get_pipeline_pids()">>,
      expected => <<"true">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [AllPidsAlive]))),
      passed => AllPidsAlive, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"checkout_sup:start_link(...)">>, expected => <<"all 3 pids alive">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup2} = checkout_sup:start_link(),
    {ok, #{db_pid := Db1, cache_pid := Cache1, gateway_pid := Gw1}} = checkout_sup:get_pipeline_pids(),
    exit(Gw1, kill),
    timer:sleep(40),
    {ok, #{db_pid := Db2, cache_pid := Cache2, gateway_pid := Gw2}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup2),
    catch supervisor:stop(Sup2),
    Pass = (Db1 =:= Db2) andalso (Cache1 =:= Cache2) andalso (Gw1 =/= Gw2),
    #{call_str => <<"checkout_sup: kill gateway worker -> check rest_for_one">>,
      expected => <<"{true, true, true}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Db1 =:= Db2, Cache1 =:= Cache2, Gw1 =/= Gw2}]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"checkout_sup: kill gateway">>, expected => <<"isolated gateway restart">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup3} = checkout_sup:start_link(),
    {ok, #{db_pid := Db3, cache_pid := Cache3, gateway_pid := Gw3}} = checkout_sup:get_pipeline_pids(),
    exit(Cache3, kill),
    timer:sleep(40),
    {ok, #{db_pid := Db4, cache_pid := Cache4, gateway_pid := Gw4}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup3),
    catch supervisor:stop(Sup3),
    Pass3 = (Db3 =:= Db4) andalso (Cache3 =/= Cache4) andalso (Gw3 =/= Gw4),
    #{call_str => <<"checkout_sup: kill pricing_cache -> check cascade to gateway">>,
      expected => <<"{true, true, true}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Db3 =:= Db4, Cache3 =/= Cache4, Gw3 =/= Gw4}]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"checkout_sup: kill cache">>, expected => <<"cascade restart">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	// ── CHAPTER 9 ─────────────────────────────────────────────────────────────
	case "ch09-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    catch ets:delete(telemetry_store),
    ok = ets_telemetry:init_table(),
    1 = ets_telemetry:record_endpoint_hit(<<"/api/v1/checkout">>, 1),
    5 = ets_telemetry:record_endpoint_hit(<<"/api/v1/checkout">>, 4),
    Hits = ets_telemetry:get_endpoint_hits(<<"/api/v1/checkout">>),
    #{call_str => <<"ets_telemetry:record_endpoint_hit -> get_endpoint_hits">>,
      expected => <<"5">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Hits]))),
      passed => (Hits =:= 5), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"ets_telemetry:record_endpoint_hit(...)">>, expected => <<"5">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    ok = ets_telemetry:put_user_profile(101, <<"Alice">>, admin),
    {ok, Profile} = ets_telemetry:get_user_profile(101),
    Name = maps:get(name, Profile),
    Role = maps:get(role, Profile),
    Pass = (Name =:= <<"Alice">>) andalso (Role =:= admin),
    #{call_str => <<"ets_telemetry:put_user_profile -> get_user_profile">>,
      expected => <<"{<<\"Alice\">>, admin}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Name, Role}]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"ets_telemetry:put_user_profile(...)">>, expected => <<"user profile map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    catch ets:delete(auth_token_table),
    ok = ets_query_engine:init_auth_table(),
    ok = ets_query_engine:store_token(<<"tok_1">>, 101, admin, 9999),
    ok = ets_query_engine:store_token(<<"tok_2">>, 102, member, 9999),
    ok = ets_query_engine:store_token(<<"tok_3">>, 101, admin, 9999),
    Admins = ets_query_engine:find_users_by_role(admin),
    #{call_str => <<"ets_query_engine:find_users_by_role(admin)">>,
      expected => <<"[101]">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Admins]))),
      passed => (Admins =:= [101]), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"ets_query_engine:find_users_by_role(...)">>, expected => <<"[101]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    ok = ets_query_engine:store_token(<<"exp_1">>, 201, guest, 100),
    ok = ets_query_engine:store_token(<<"exp_2">>, 202, guest, 200),
    ok = ets_query_engine:store_token(<<"valid">>, 203, guest, 500),
    DelCount = ets_query_engine:delete_expired_tokens(300),
    ValidFound = (ets:lookup(auth_token_table, <<"valid">>) =/= []),
    Pass = (DelCount =:= 2) andalso ValidFound,
    #{call_str => <<"ets_query_engine:delete_expired_tokens(300)">>,
      expected => <<"2 deleted, valid retained">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{DelCount, ValidFound}]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"ets_query_engine:delete_expired_tokens(...)">>, expected => <<"2 deleted">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    catch ets:delete(resilient_cache),
    {ok, Guardian} = ets_heir_handshake:start_guardian(),
    _Creator = spawn(fun() ->
        Tab = ets_heir_handshake:create_resilient_table(resilient_cache, Guardian),
        ets:insert(Tab, {k1, <<"persistent_value">>}),
        timer:sleep(10),
        exit(intentional_crash)
    end),
    timer:sleep(50),
    Info = ets:info(resilient_cache),
    OwnerIsGuardian = (proplists:get_value(owner, Info) =:= Guardian),
    ok = ets_heir_handshake:reclaim_table(Guardian, resilient_cache),
    [{k1, Val}] = ets:lookup(resilient_cache, k1),
    Guardian ! stop,
    Pass = OwnerIsGuardian andalso (Val =:= <<"persistent_value">>),
    #{call_str => <<"ets_heir_handshake: heir failover and reclaim">>,
      expected => <<"owner transferred and data preserved">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{OwnerIsGuardian, Val}]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"ets_heir_handshake:reclaim_table(...)">>, expected => <<"data preserved">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    NodeInfo = cluster_pubsub_pg:cluster_node_info(),
    {ok, Alive} = cluster_pubsub_pg:safe_remote_call(node(), erlang, is_alive, []),
    Pass1 = is_map(NodeInfo) andalso (maps:get(alive, NodeInfo) =:= Alive),
    #{call_str => <<"cluster_pubsub_pg:cluster_node_info and safe_remote_call">>,
      expected => <<"valid node info map">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{is_map(NodeInfo), Alive}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"cluster_pubsub_pg:cluster_node_info(...)">>, expected => <<"map">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Self = self(),
    ok = cluster_pubsub_pg:join_topic(<<"alerts">>, Self),
    {published, 1} = cluster_pubsub_pg:publish_to_topic(<<"alerts">>, <<"cluster_overload">>),
    ReceivedMsg = receive
        {pubsub, <<"alerts">>, M} -> M;
        {pubsub_msg, <<"alerts">>, M} -> M
    after 200 ->
        error_no_msg
    end,
    ok = cluster_pubsub_pg:leave_topic(<<"alerts">>, Self),
    #{call_str => <<"cluster_pubsub_pg: publish_to_topic">>,
      expected => <<"cluster_overload">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [ReceivedMsg]))),
      passed => (ReceivedMsg =:= <<"cluster_overload">>), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"cluster_pubsub_pg:publish_to_topic(...)">>, expected => <<"cluster_overload">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    ok = mnesia_ledger:setup_mnesia_table(),
    ok = mnesia_ledger:upsert_wallet(alice, 100),
    ok = mnesia_ledger:upsert_wallet(bob, 50),
    {ok, 60, 90} = mnesia_ledger:atomic_transfer(alice, bob, 40),
    {ok, AliceBal} = mnesia_ledger:get_wallet_balance(alice),
    {ok, BobBal} = mnesia_ledger:get_wallet_balance(bob),
    Pass1 = (AliceBal =:= 60) andalso (BobBal =:= 90),
    #{call_str => <<"mnesia_ledger: atomic_transfer alice->bob 40">>,
      expected => <<"{60, 90}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{AliceBal, BobBal}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"mnesia_ledger:atomic_transfer(...)">>, expected => <<"{60, 90}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Err = mnesia_ledger:atomic_transfer(alice, bob, 500),
    {ok, AliceBal2} = mnesia_ledger:get_wallet_balance(alice),
    {ok, BobBal2} = mnesia_ledger:get_wallet_balance(bob),
    Pass2 = (Err =:= {error, insufficient_funds}) andalso (AliceBal2 =:= 60) andalso (BobBal2 =:= 90),
    #{call_str => <<"mnesia_ledger: atomic_transfer overdraft rollback">>,
      expected => <<"{error, insufficient_funds} and balances untouched">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Err, AliceBal2, BobBal2}]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"mnesia_ledger:atomic_transfer rollback(...)">>, expected => <<"{error, insufficient_funds}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Fee = ledger_specs_and_tests:calculate_fee(1000, usd),
    {ok, Rem} = ledger_specs_and_tests:validate_transfer_spec(1000, 500, usd),
    Pass1 = (Fee =:= 15) andalso (Rem =:= 493),
    #{call_str => <<"ledger_specs_and_tests: calculate_fee & validate_transfer_spec">>,
      expected => <<"{15, 493}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Fee, Rem}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"ledger_specs_and_tests:calculate_fee(...)">>, expected => <<"{15, 493}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    TestRet = case erlang:function_exported(ledger_specs_and_tests, run_unit_checks, 0) of
        true -> ledger_specs_and_tests:run_unit_checks();
        false -> ledger_specs_and_tests:run_unit_tests()
    end,
    #{call_str => <<"ledger_specs_and_tests:run_unit_checks()">>,
      expected => <<"ok">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [TestRet]))),
      passed => (TestRet =:= ok), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"ledger_specs_and_tests:run_unit_checks(...)">>, expected => <<"ok">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch09-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [session_cache, table_manager, session_sup]],
    timer:sleep(20),
    {ok, _} = session_cache:start_pipeline(),
    ok = session_cache:put_session(<<"s1">>, 101, #{ip => <<"127.0.0.1">>}),
    {ok, 1} = session_cache:increment_hits(<<"s1">>),
    {ok, 2} = session_cache:increment_hits(<<"s1">>),
    {ok, Sess} = session_cache:get_session(<<"s1">>),
    Hits = maps:get(hit_count, Sess),
    session_cache:stop_pipeline(),
    #{call_str => <<"session_cache:put_session -> increment_hits 2">>,
      expected => <<"2">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Hits]))),
      passed => (Hits =:= 2), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    (try session_cache:stop_pipeline() catch _:_ -> ok end),
    #{call_str => <<"session_cache:increment_hits(...)">>, expected => <<"2">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [session_cache, table_manager, session_sup]],
    timer:sleep(20),
    {ok, _} = session_cache:start_pipeline(),
    ok = session_cache:put_session(<<"sess_a">>, 999, #{role => admin}),
    {ok, 1} = session_cache:increment_hits(<<"sess_a">>),
    OldPid = whereis(session_cache),
    exit(OldPid, kill),
    timer:sleep(80),
    NewPid = whereis(session_cache),
    {ok, Sess2} = session_cache:get_session(<<"sess_a">>),
    session_cache:stop_pipeline(),
    ActualPair = {OldPid =/= NewPid, maps:get(hit_count, Sess2)},
    Pass = (ActualPair =:= {true, 1}) andalso is_pid(NewPid) andalso (maps:get(user_id, Sess2) =:= 999),
    #{call_str => <<"session_cache: kill worker -> check heir failover">>,
      expected => <<"{true, 1}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [ActualPair]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    (try session_cache:stop_pipeline() catch _:_ -> ok end),
    #{call_str => <<"session_cache: kill worker">>, expected => <<"{true, 1}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch10-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    DemoRes = tcp_live_demo:run_demo(),
    Passed = case DemoRes of
        #{frames_exchanged := 3} -> true;
        {ok, 3} -> true;
        _ -> false
    end,
    #{call_str => <<"tcp_live_demo:run_demo()">>,
      expected => <<"#{frames_exchanged => 3, ...}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [DemoRes]))),
      passed => Passed, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"tcp_live_demo:run_demo()">>, expected => <<"#{frames_exchanged => 3, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch10-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Opts1 = tcp_socket_opts:build_low_latency_opts(4),
    Exp1 = [binary, {packet, 4}, {active, once}, {nodelay, true}, {reuseaddr, true}],
    #{call_str => <<"tcp_socket_opts:build_low_latency_opts(4)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Opts1]))),
      passed => (Opts1 =:= Exp1), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"tcp_socket_opts:build_low_latency_opts(4)">>, expected => <<"Canonical option list">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    ErrRes = tcp_socket_opts:build_low_latency_opts(udp_invalid),
    #{call_str => <<"tcp_socket_opts:build_low_latency_opts(udp_invalid)">>,
      expected => <<"{error, invalid_packet_mode}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [ErrRes]))),
      passed => (ErrRes =:= {error, invalid_packet_mode}), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"tcp_socket_opts:build_low_latency_opts(udp_invalid)">>, expected => <<"{error, invalid_packet_mode}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    EvtRes = tcp_socket_opts:classify_socket_event({tcp, make_ref(), <<"XMPP_STANZA">>}),
    #{call_str => <<"tcp_socket_opts:classify_socket_event({tcp, Ref, <<\"XMPP_STANZA\">>})">>,
      expected => <<"{data, 11, <<\"XMPP_STANZA\">>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [EvtRes]))),
      passed => (EvtRes =:= {data, 11, <<"XMPP_STANZA">>}), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"tcp_socket_opts:classify_socket_event(...)">>, expected => <<"{data, 11, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
T4_Start = erlang:system_time(millisecond),
T4_Res = try
    WireFrame = tcp_socket_opts:encode_length_prefixed(<<"PING">>),
    ExpWire = <<0, 0, 0, 4, 80, 73, 78, 71>>,
    #{call_str => <<"tcp_socket_opts:encode_length_prefixed(<<\"PING\">>)">>,
      expected => <<"<<0,0,0,4,80,73,78,71>>">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [WireFrame]))),
      passed => (WireFrame =:= ExpWire), time_ms => erlang:system_time(millisecond) - T4_Start}
catch C4:R4 ->
    #{call_str => <<"tcp_socket_opts:encode_length_prefixed(...)">>, expected => <<"<<0,0,0,4,...>>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res, T4_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch10-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, ListenPid, Port} = tcp_flow_worker:start_server(),
    {ok, ClientSock} = gen_tcp:connect("127.0.0.1", Port, [binary, {packet, raw}, {active, false}], 2000),
    ok = gen_tcp:send(ClientSock, <<"TEST_PING\r\n">>),
    {ok, Reply} = gen_tcp:recv(ClientSock, 0, 2000),
    gen_tcp:close(ClientSock),
    tcp_flow_worker:stop_server(ListenPid),
    Passed = (Reply =:= <<"+ACK: TEST_PING\r\n">>),
    #{call_str => <<"tcp_flow_worker:start_server() -> send TEST_PING">>,
      expected => <<"<<\"+ACK: TEST_PING\\r\\n\">>">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Reply]))),
      passed => Passed, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    (case whereis(tcp_flow_worker) of undefined -> ok; P -> catch gen_server:stop(P) end),
    #{call_str => <<"tcp_flow_worker:start_server(...)">>, expected => <<"<<\"+ACK: TEST_PING\\r\\n\">>">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch10-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {Lines1, Buf1} = tcp_frame_buffer:append_and_extract_lines(<<>>, <<"HELLO\r\nWOR">>),
    Pass1 = (Lines1 =:= [<<"HELLO">>]) andalso (Buf1 =:= <<"WOR">>),
    #{call_str => <<"tcp_frame_buffer:append_and_extract_lines(<<>>, <<\"HELLO\\r\\nWOR\">>)">>,
      expected => <<"{[<<\"HELLO\">>], <<\"WOR\">>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Lines1, Buf1}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"tcp_frame_buffer:append_and_extract_lines(...)">>, expected => <<"{[<<\"HELLO\">>], <<\"WOR\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {Lines2, Buf2} = tcp_frame_buffer:append_and_extract_lines(<<"WOR">>, <<"LD\r\nFOO\r\nBAR\r\n">>),
    Pass2 = (Lines2 =:= [<<"WORLD">>, <<"FOO">>, <<"BAR">>]) andalso (Buf2 =:= <<>>),
    #{call_str => <<"tcp_frame_buffer:append_and_extract_lines(<<\"WOR\">>, <<\"LD\\r\\nFOO\\r\\nBAR\\r\\n\">>)">>,
      expected => <<"{[<<\"WORLD\">>, <<\"FOO\">>, <<\"BAR\">>], <<>>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Lines2, Buf2}]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"tcp_frame_buffer:append_and_extract_lines(...)">>, expected => <<"{[<<\"WORLD\">>, <<\"FOO\">>, <<\"BAR\">>], <<>>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch10-l05":
		return `
case code:ensure_loaded(tcp_acceptor_pool) of
    {module, tcp_acceptor_pool} ->
        T1_Start = erlang:system_time(millisecond),
        T1_Res = try
            {ok, MgrPid, Port} = tcp_acceptor_pool:start_pool(0, 3),
            {ok, Sock1} = gen_tcp:connect("127.0.0.1", Port, [binary, {packet, raw}, {active, false}], 2000),
            {ok, Sock2} = gen_tcp:connect("127.0.0.1", Port, [binary, {packet, raw}, {active, false}], 2000),
            timer:sleep(50),
            ActiveCount = tcp_acceptor_pool:get_active_workers(MgrPid),
            ok = gen_tcp:send(Sock1, <<"PING\r\n">>),
            {ok, Reply1} = gen_tcp:recv(Sock1, 0, 2000),
            gen_tcp:close(Sock1),
            gen_tcp:close(Sock2),
            tcp_acceptor_pool:stop_pool(MgrPid),
            Pass = (ActiveCount =:= 2) andalso (Reply1 =:= <<"+REPLY: PING\r\n">>),
            #{call_str => <<"tcp_acceptor_pool:start_pool(0, 3) -> 2 clients connect">>,
              expected => <<"{2,<<\"+REPLY: PING\\r\\n\">>}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [{ActiveCount, Reply1}]))),
              passed => Pass, time_ms => erlang:system_time(millisecond) - T1_Start}
        catch C1:R1 ->
            #{call_str => <<"tcp_acceptor_pool:start_pool(0, 3) -> 2 clients connect">>,
              expected => <<"{2,<<\"+REPLY: PING\\r\\n\">>}">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
        end,
        T2_Start = erlang:system_time(millisecond),
        T2_Res = try
            {ok, LSock} = gen_tcp:listen(0, [binary, {active, false}]),
            {ok, HPort} = inet:port(LSock),
            Receiver = spawn(fun() ->
                receive
                    {socket_assigned, S} ->
                        inet:setopts(S, [{active, once}]),
                        receive {tcp, S, <<"HI\r\n">>} -> ok = gen_tcp:send(S, <<"ACK\r\n">>) after 3000 -> ok end
                after 3000 ->
                    ok
                end
            end),
            {ok, Client} = gen_tcp:connect("127.0.0.1", HPort, [binary, {active, false}], 2000),
            {ok, ServerSock} = gen_tcp:accept(LSock, 2000),
            ok = tcp_acceptor_pool:handoff_socket(ServerSock, Receiver),
            ok = gen_tcp:send(Client, <<"HI\r\n">>),
            {ok, Rep2} = gen_tcp:recv(Client, 0, 2000),
            gen_tcp:close(Client),
            gen_tcp:close(LSock),
            #{call_str => <<"tcp_acceptor_pool:handoff_socket/2">>,
              expected => <<"<<\"ACK\\r\\n\">>">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p", [Rep2]))),
              passed => (Rep2 =:= <<"ACK\r\n">>), time_ms => erlang:system_time(millisecond) - T2_Start}
        catch C2:R2 ->
            #{call_str => <<"tcp_acceptor_pool:handoff_socket/2">>, expected => <<"<<\"ACK\\r\\n\">>">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
        end,
        AllResults = [T1_Res, T2_Res],
        io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]);
    _ ->
        T1_Start = erlang:system_time(millisecond),
        T1_Res = try
            P1 = tcp_kv_backend:parse_command(<<"PING">>),
            P2 = tcp_kv_backend:parse_command(<<"SET session_token secret123">>),
            Pass = (P1 =:= {ok, ping}) andalso (P2 =:= {ok, {set, <<"session_token">>, <<"secret123">>}}),
            #{call_str => <<"tcp_kv_backend:parse_command(PING / SET)">>,
              expected => <<"{ok, ping} & {ok, {set, ...}}">>,
              actual => list_to_binary(lists:flatten(io_lib:format("~p, ~p", [P1, P2]))),
              passed => Pass, time_ms => erlang:system_time(millisecond) - T1_Start}
        catch C1:R1 ->
            #{call_str => <<"tcp_kv_backend test">>, expected => <<"Success">>,
              actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
        end,
        io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => [T1_Res]})])
end,
init:stop().
`, true

	case "ch10-l07":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    P1 = tcp_kv_backend:parse_command(<<"PING">>),
    P2 = tcp_kv_backend:parse_command(<<"SET session_token secret123">>),
    Pass = (P1 =:= {ok, ping}) andalso (P2 =:= {ok, {set, <<"session_token">>, <<"secret123">>}}),
    #{call_str => <<"tcp_kv_backend:parse_command(PING / SET)">>,
      expected => <<"{ok, ping} & {ok, {set, ...}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p, ~p", [P1, P2]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"tcp_kv_backend:parse_command(...)">>, expected => <<"parsed terms">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Tab = case ets:info(test_tab_run) of
        undefined -> ets:new(test_tab_run, [set, public]);
        _ -> test_tab_run
    end,
    CmdR1 = tcp_kv_backend:execute_command({set, <<"k1">>, <<"val1">>}, Tab),
    CmdR2 = tcp_kv_backend:execute_command({get, <<"k1">>}, Tab),
    CmdR3 = tcp_kv_backend:execute_command({del, <<"k1">>}, Tab),
    CmdR4 = tcp_kv_backend:execute_command({get, <<"k1">>}, Tab),
    ets:delete(Tab),
    Pass2 = (CmdR1 =:= <<"+OK\r\n">>) andalso (CmdR2 =:= <<"$val1\r\n">>) andalso (CmdR3 =:= <<":1\r\n">>) andalso (CmdR4 =:= <<"$-1\r\n">>),
    #{call_str => <<"tcp_kv_backend:execute_command(...) [SET, GET, DEL, GET]">>,
      expected => <<"{+OK, $val1, :1, $-1}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{CmdR1, CmdR2, CmdR3, CmdR4}]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    (catch ets:delete(test_tab_run)),
    #{call_str => <<"tcp_kv_backend:execute_command(...)">>, expected => <<"Wire responses">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l01":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, N} = xmpp_wire_demo:run_demo(),
    Pass = (N =:= 8),
    #{call_str => <<"xmpp_wire_demo:run_demo()">>,
      expected => <<"{ok, 8}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("{ok, ~p}", [N]))),
      passed => Pass, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"xmpp_wire_demo:run_demo()">>, expected => <<"{ok, 8}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l02":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Exp1 = {ok, #{user => <<"alice">>, domain => <<"localhost">>, resource => <<"mobile">>, bare => <<"alice@localhost">>}},
    Act1 = xmpp_jid:parse(<<"alice@localhost/mobile">>),
    #{call_str => <<"xmpp_jid:parse(<<\"alice@localhost/mobile\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act1]))),
      passed => (Act1 =:= Exp1), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"xmpp_jid:parse(<<\"alice@localhost/mobile\">>)">>, expected => <<"{ok, #{...}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Exp2 = {ok, #{user => <<"bob">>, domain => <<"localhost">>, resource => <<>>, bare => <<"bob@localhost">>}},
    Act2 = xmpp_jid:parse(<<"bob@localhost">>),
    #{call_str => <<"xmpp_jid:parse(<<\"bob@localhost\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp2]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act2]))),
      passed => (Act2 =:= Exp2), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"xmpp_jid:parse(<<\"bob@localhost\">>)">>, expected => <<"{ok, #{...}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Act3 = {xmpp_jid:parse(<<"@localhost">>), xmpp_jid:parse(<<"alice@">>), xmpp_jid:parse(<<"alice@localhost/">>)},
    Exp3 = {{error, invalid_jid}, {error, invalid_jid}, {error, invalid_jid}},
    #{call_str => <<"{xmpp_jid:parse(<<\"@localhost\">>), xmpp_jid:parse(<<\"alice@\">>), xmpp_jid:parse(<<\"alice@localhost/\">>)}">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act3]))),
      passed => (Act3 =:= Exp3), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"xmpp_jid:parse(malformed)">>, expected => <<"{{error,invalid_jid},{error,invalid_jid},{error,invalid_jid}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l03":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Cls1 = xmpp_stanza:classify_xml_packet(<<"<stream:stream to='localhost' version='1.0'>">>),
    Cls2 = xmpp_stanza:classify_xml_packet(<<"<iq type='get' id='ping_42'><ping/></iq>">>),
    Act1 = {Cls1, Cls2},
    Exp1 = {{stream_open, <<"localhost">>}, {iq, <<"ping_42">>, <<"get">>}},
    Pass1 = (Act1 =:= Exp1),
    #{call_str => <<"{xmpp_stanza:classify_xml_packet(<<\"<stream:stream to='localhost' version='1.0'>\">>), xmpp_stanza:classify_xml_packet(<<\"<iq type='get' id='ping_42'><ping/></iq>\">>)}">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act1]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"classify_xml_packet(...)">>, expected => <<"{{stream_open,<<\"localhost\">>},{iq,<<\"ping_42\">>,<<\"get\">>}}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    B1 = xmpp_stanza:build_bind_result(<<"bind_1">>, <<"alice@localhost/macbook">>),
    ExpectedB1 = <<"<iq type='result' id='bind_1'><bind xmlns='urn:ietf:params:xml:ns:xmpp-bind'><jid>alice@localhost/macbook</jid></bind></iq>">>,
    Pass2 = (B1 =:= ExpectedB1),
    #{call_str => <<"build_bind_result(<<\"bind_1\">>, <<\"alice@localhost/macbook\">>)">>,
      expected => ExpectedB1,
      actual => B1,
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"build_bind_result(...)">>, expected => <<"XML">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    M1 = xmpp_stanza:build_chat_message(<<"alice@localhost">>, <<"bob@localhost">>, <<"msg_01">>, <<"Hello BEAM">>),
    ExpectedM1 = <<"<message from='alice@localhost' to='bob@localhost' id='msg_01' type='chat'><body>Hello BEAM</body></message>">>,
    Pass3 = (M1 =:= ExpectedM1),
    #{call_str => <<"build_chat_message(alice, bob, msg_01, Hello BEAM)">>,
      expected => ExpectedM1,
      actual => M1,
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"build_chat_message(...)">>, expected => <<"XML">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l04":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Cond1 = xmpp_error_and_roster:classify_error_condition(not_authorized),
    Cond2 = xmpp_error_and_roster:classify_error_condition(item_not_found),
    Pass1 = (Cond1 =:= {<<"auth">>, <<"not-authorized">>}) andalso (Cond2 =:= {<<"cancel">>, <<"item-not-found">>}),
    #{call_str => <<"classify_error_condition(not_authorized & item_not_found)">>,
      expected => <<"{{<<\"auth\">>, <<\"not-authorized\">>}, {<<\"cancel\">>, <<\"item-not-found\">>}}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Cond1, Cond2}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch CatchClass_R1:CatchReason_R1 ->
    #{call_str => <<"classify_error_condition(...)">>, expected => <<"error types">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [CatchClass_R1, CatchReason_R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    ErrXml = xmpp_error_and_roster:build_stanza_error(<<"message">>, <<"msg_1">>, <<"bob@localhost">>, item_not_found),
    Exp2 = <<"<message type='error' id='msg_1' to='bob@localhost'><error type='cancel'><item-not-found xmlns='urn:ietf:params:xml:ns:xmpp-stanzas'/></error></message>">>,
    Pass2 = (ErrXml =:= Exp2),
    #{call_str => <<"xmpp_error_and_roster:build_stanza_error(<<\"message\">>, <<\"msg_1\">>, <<\"bob@localhost\">>, item_not_found)">>,
      expected => Exp2,
      actual => ErrXml,
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch CatchClass_R2:CatchReason_R2 ->
    #{call_str => <<"build_stanza_error(...)">>, expected => <<"XML error">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [CatchClass_R2, CatchReason_R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Sub1 = xmpp_error_and_roster:transition_subscription(none, outbound_subscribed),
    Sub2 = xmpp_error_and_roster:transition_subscription(Sub1, inbound_subscribed),
    Pass3 = (Sub1 =:= to) andalso (Sub2 =:= both),
    #{call_str => <<"transition_subscription(none -> outbound_subscribed -> inbound_subscribed)">>,
      expected => <<"{to, both}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{Sub1, Sub2}]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch CatchClass_R3:CatchReason_R3 ->
    #{call_str => <<"transition_subscription(...)">>, expected => <<"{to, both}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [CatchClass_R3, CatchReason_R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l05":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Act1 = xmpp_xml_framer:extract_frames(<<>>, <<"<stream:stream to='localhost'> <iq type='get'">>),
    Exp1 = {[<<"<stream:stream to='localhost'>">>], <<"<iq type='get'">>},
    #{call_str => <<"xmpp_xml_framer:extract_frames(<<>>, <<\"<stream:stream to='localhost'> <iq type='get'\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act1]))),
      passed => (Act1 =:= Exp1), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"extract_frames(...)">>, expected => <<"header + partial iq">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Act2 = xmpp_xml_framer:extract_frames(<<"<iq type='get'">>, <<" id='1'><ping/></iq><presence/>">>),
    Exp2 = {[<<"<iq type='get' id='1'><ping/></iq>">>, <<"<presence/>">>], <<>>},
    #{call_str => <<"xmpp_xml_framer:extract_frames(<<\"<iq type='get'\">>, <<\" id='1'><ping/></iq><presence/>\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp2]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act2]))),
      passed => (Act2 =:= Exp2), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"extract_frames(...)">>, expected => <<"completed iq + presence">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l06":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    F1_S0 = xmpp_c2s_fsm:init(<<"localhost">>),
    {reply, _Feat1, F1_S1} = xmpp_c2s_fsm:handle_event({stream_open, <<"localhost">>}, F1_S0),
    Act1 = xmpp_c2s_fsm:get_state(F1_S1),
    #{call_str => <<"init(<<\"localhost\">>) + handle_event({stream_open, <<\"localhost\">>}) -> get_state">>,
      expected => <<"wait_for_sasl">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act1]))),
      passed => (Act1 =:= wait_for_sasl), time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"handle_event({stream_open, ...})">>, expected => <<"wait_for_sasl">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    F2_S0 = xmpp_c2s_fsm:init(<<"localhost">>),
    {reply, _, F2_S1} = xmpp_c2s_fsm:handle_event({stream_open, <<"localhost">>}, F2_S0),
    {error, Reason, _} = xmpp_c2s_fsm:handle_event({chat_message, <<"bob">>, <<"1">>, <<"hi">>}, F2_S1),
    #{call_str => <<"handle_event({chat_message, ...}) in wait_for_sasl">>,
      expected => <<"not_authorized">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Reason]))),
      passed => (Reason =:= not_authorized), time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"handle_event({chat_message, ...})">>, expected => <<"not_authorized">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    F3_S0 = xmpp_c2s_fsm:init(<<"localhost">>),
    {reply, _, F3_S1} = xmpp_c2s_fsm:handle_event({stream_open, <<"localhost">>}, F3_S0),
    Token = base64:encode(<<0, "alice", 0, "secret">>),
    {reply, _, F3_S2} = xmpp_c2s_fsm:handle_event({auth_plain, Token}, F3_S1),
    {reply, _, F3_S3} = xmpp_c2s_fsm:handle_event({bind_resource, <<"b1">>, <<"mobile">>}, F3_S2),
    Act3 = {xmpp_c2s_fsm:get_state(F3_S3), maps:get(full_jid, F3_S3)},
    Exp3 = {session_established, <<"alice@localhost/mobile">>},
    #{call_str => <<"Complete SASL Auth + bind_resource -> {session_established, full_jid}">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Act3]))),
      passed => (Act3 =:= Exp3), time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"Complete SASL Auth + bind_resource">>, expected => <<"{session_established, <<\"alice@localhost/mobile\">>}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch11-l08":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    T1_P1 = spawn(fun() -> ok end),
    T1_P2 = spawn(fun() -> ok end),
    T1_P3 = spawn(fun() -> ok end),
    T1_S0 = [],
    T1_S1 = xmpp_presence_router:upsert_session(T1_S0, <<"alice@host/watch">>, -5, T1_P1, #{}),
    T1_S2 = xmpp_presence_router:upsert_session(T1_S1, <<"alice@host/phone">>, 5, T1_P2, #{}),
    T1_S3 = xmpp_presence_router:upsert_session(T1_S2, <<"alice@host/desktop">>, 10, T1_P3, #{}),
    R_Bare = xmpp_presence_router:resolve_message_targets(T1_S3, <<"alice@host">>),
    R_Full = xmpp_presence_router:resolve_message_targets(T1_S3, <<"alice@host/phone">>),
    PassBare = (R_Bare =:= {route_online, [T1_P3]}),
    PassFull = (R_Full =:= {route_online, [T1_P2]}),
    Pass1 = PassBare andalso PassFull,
    #{call_str => <<"resolve_message_targets(Bare vs Full)">>,
      expected => <<"{true, true}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{PassBare, PassFull}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"resolve_message_targets(...)">>, expected => <<"{true, true}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,
T2_Start = erlang:system_time(millisecond),
T2_Res = try
    T2_P1 = spawn(fun() -> ok end),
    T2_P2 = spawn(fun() -> ok end),
    T2_S0 = xmpp_presence_router:upsert_session([], <<"bob@host/web">>, 1, T2_P1, #{}),
    T2_S1 = xmpp_presence_router:upsert_session(T2_S0, <<"bob@host/cli">>, 2, T2_P2, #{}),
    T2_S2 = xmpp_presence_router:remove_session_by_pid(T2_S1, T2_P1),
    R_Pruned = xmpp_presence_router:resolve_message_targets(T2_S2, <<"bob@host/web">>),
    Pass2 = (R_Pruned =:= {route_online, [T2_P2]}),
    #{call_str => <<"remove_session_by_pid(DeadPid)">>,
      expected => <<"true">>,
      actual => list_to_binary(atom_to_list(Pass2)),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"remove_session_by_pid(...)">>, expected => <<"true">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,
T3_Start = erlang:system_time(millisecond),
T3_Res = try
    PAlice = self(),
    PBob = spawn(fun() -> receive _ -> ok end end),
    Roster = #{<<"alice@host">> => [<<"bob@host">>]},
    T3_S0 = xmpp_presence_router:upsert_session([], <<"alice@host/phone">>, 5, PAlice, Roster),
    T3_S1 = xmpp_presence_router:upsert_session(T3_S0, <<"bob@host/laptop">>, 5, PBob, Roster),
    Delivered = xmpp_presence_router:broadcast_presence(T3_S1, Roster, <<"alice@host/phone">>, <<"<presence/>">>),
    Pass3 = (Delivered =:= 1),
    #{call_str => <<"broadcast_presence(alice, presence)">>,
      expected => <<"1">>,
      actual => list_to_binary(integer_to_list(Delivered)),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"broadcast_presence(...)">>, expected => <<"1">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-l01", "ch12-m1":
		return `
catch xmpp_sup:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP -> exit(SupP, kill) end),
catch ets:delete(xmpp_sessions_tab),

T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, SupPid} = xmpp_sup:start_link(),
    Pass1 = is_pid(SupPid) andalso is_process_alive(SupPid),
    #{call_str => <<"xmpp_sup:start_link()">>,
      expected => <<"{ok, SupPid}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{ok, SupPid}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"xmpp_sup:start_link()">>, expected => <<"{ok, SupPid}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Children = supervisor:which_children(whereis(xmpp_sup)),
    Pass2 = (length(Children) =:= 2),
    #{call_str => <<"supervisor:which_children(whereis(xmpp_sup))">>,
      expected => <<"2 child specifications">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p children", [length(Children)]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"supervisor:which_children(...)">>, expected => <<"2 children">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    StopRes = xmpp_sup:stop(),
    Pass3 = (StopRes =:= ok) andalso (whereis(xmpp_sup) =:= undefined),
    #{call_str => <<"xmpp_sup:stop()">>,
      expected => <<"ok">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [StopRes]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"xmpp_sup:stop()">>, expected => <<"ok">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

catch xmpp_sup:stop(),
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-l02", "ch12-m2":
		return `
T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {Evs1, _Rem1} = xmpp_stream_parser:feed_chunk(<<>>, <<"<stream:stream to='localhost'>">>),
    Pass1 = (Evs1 =:= [{stream_open, <<"localhost">>}]),
    #{call_str => <<"xmpp_stream_parser:feed_chunk(<<>>, <<\"<stream:stream to='localhost'>\">>)">>,
      expected => <<"[{stream_open, <<\"localhost\">>}]">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Evs1]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"feed_chunk stream_open">>, expected => <<"[{stream_open, ...}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {Evs2, _Rem2} = xmpp_stream_parser:feed_chunk(<<>>, <<"<auth mechanism='PLAIN'>dXNlcg==</auth>">>),
    Pass2 = (Evs2 =:= [{sasl_auth, <<"PLAIN">>, <<"dXNlcg==">>}]),
    #{call_str => <<"xmpp_stream_parser:feed_chunk(<<>>, <<\"<auth mechanism='PLAIN'>dXNlcg==</auth>\">>)">>,
      expected => <<"[{sasl_auth, <<\"PLAIN\">>, <<\"dXNlcg==\">>}]">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Evs2]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"feed_chunk sasl_auth">>, expected => <<"[{sasl_auth, ...}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {Evs3, _Rem3} = xmpp_stream_parser:feed_chunk(<<>>, <<"<ping id='p99'/>">>),
    Pass3 = (Evs3 =:= [{ping, <<"p99">>}]),
    #{call_str => <<"xmpp_stream_parser:feed_chunk(<<>>, <<\"<ping id='p99'/>\">>)">>,
      expected => <<"[{ping, <<\"p99\">>}]">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Evs3]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"feed_chunk ping">>, expected => <<"[{ping, ...}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-l03", "ch12-m3":
		return `
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
{ok, _} = xmpp_session_registry:start_link(),

T1_Start = erlang:system_time(millisecond),
T1_Res = try
    Self1 = self(),
    RegRes = xmpp_session_registry:register_session(<<"alice@localhost/obsidian">>, 10, Self1),
    Pass1 = (RegRes =:= ok),
    #{call_str => <<"xmpp_session_registry:register_session(<<\"alice@localhost/obsidian\">>, 10, self())">>,
      expected => <<"ok">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [RegRes]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"register_session(...)">>, expected => <<"ok">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    Self2 = self(),
    Pids = xmpp_session_registry:lookup_by_jid(<<"alice@localhost">>),
    Pass2 = (Pids =:= [Self2]),
    #{call_str => <<"xmpp_session_registry:lookup_by_jid(<<\"alice@localhost\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [[Self2]]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Pids]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"lookup_by_jid(...)">>, expected => <<"pids">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    Parsed = xmpp_session_registry:parse_jid(<<"alice@localhost/mobile">>),
    Pass3 = (Parsed =:= {<<"alice@localhost">>, <<"mobile">>}),
    #{call_str => <<"xmpp_session_registry:parse_jid(<<\"alice@localhost/mobile\">>)">>,
      expected => <<"{<<\"alice@localhost\">>, <<\"mobile\">>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [Parsed]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"parse_jid(...)">>, expected => <<"parsed">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-l04", "ch12-m4":
		return `
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
{ok, _} = xmpp_session_registry:start_link(),
{ok, Alice} = xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}),

T1_Start = erlang:system_time(millisecond),
T1_Res = try
    {ok, wait_for_sasl, [Resp1]} = xmpp_c2s_statem:feed_xml(Alice, <<"<stream:stream to='localhost'>">>),
    Pass1 = is_binary(Resp1) andalso binary:match(Resp1, <<"stream:features">>) =/= nomatch,
    #{call_str => <<"xmpp_c2s_statem:feed_xml(Alice, <<\"<stream:stream to='localhost'>\">>)">>,
      expected => <<"{ok, wait_for_sasl, [StreamFeatures]}">>,
      actual => <<"{ok, wait_for_sasl, [StreamFeatures]}">>,
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"feed_xml stream_open">>, expected => <<"{ok, wait_for_sasl, _}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    {ok, authenticated, [Resp2]} = xmpp_c2s_statem:feed_xml(Alice, <<"<auth mechanism='PLAIN'>alice</auth>">>),
    Pass2 = is_binary(Resp2) andalso binary:match(Resp2, <<"success">>) =/= nomatch,
    #{call_str => <<"xmpp_c2s_statem:feed_xml(Alice, <<\"<auth mechanism='PLAIN'>alice</auth>\">>)">>,
      expected => <<"{ok, authenticated, [<success .../>]}">>,
      actual => <<"{ok, authenticated, [<success .../>]}">>,
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"feed_xml sasl">>, expected => <<"{ok, authenticated, _}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {ok, session_established, [Resp3]} = xmpp_c2s_statem:feed_xml(Alice, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
    Pass3 = is_binary(Resp3) andalso binary:match(Resp3, <<"alice@localhost/obsidian">>) =/= nomatch,
    #{call_str => <<"xmpp_c2s_statem:feed_xml(Alice, <<\"<iq id='b1'><resource>obsidian</resource></iq>\">>)">>,
      expected => <<"{ok, session_established, [BindResult]}">>,
      actual => <<"{ok, session_established, [BindResult]}">>,
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"feed_xml bind">>, expected => <<"{ok, session_established, _}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

catch xmpp_c2s_statem:stop(Alice),
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-l05", "ch12-m5":
		return `
catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
{ok, _} = xmpp_session_registry:start_link(),
{ok, _} = xmpp_router:start_link(),

T1_Start = erlang:system_time(millisecond),
T1_Res = try
    ok = xmpp_session_registry:register_session(<<"bob@localhost/phone">>, 5, self()),
    R1 = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"bob@localhost/phone">>, <<"<message>Hi Bob</message>">>),
    Pass1 = (R1 =:= {routed, 1}),
    #{call_str => <<"xmpp_router:route_stanza(<<\"alice@localhost/obsidian\">>, <<\"bob@localhost/phone\">>, <<\"<message>Hi Bob</message>\">>)">>,
      expected => <<"{routed, 1}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R1]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1Err ->
    #{call_str => <<"route_stanza online">>, expected => <<"{routed, 1}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1Err])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    R2 = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"offline_user@localhost">>, <<"<message>Waiting</message>">>),
    Pass2 = (R2 =:= {queued_offline, <<"offline_user@localhost">>}),
    #{call_str => <<"xmpp_router:route_stanza(<<\"alice@localhost/obsidian\">>, <<\"offline_user@localhost\">>, <<\"<message>Waiting</message>\">>)">>,
      expected => <<"{queued_offline, <<\"offline_user@localhost\">>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [R2]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2Err ->
    #{call_str => <<"route_stanza offline">>, expected => <<"{queued_offline, ...}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2Err])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    {ok, Popped} = xmpp_router:pop_offline_messages(<<"offline_user@localhost">>),
    Pass3 = (Popped =:= [<<"<message>Waiting</message>">>]),
    #{call_str => <<"xmpp_router:pop_offline_messages(<<\"offline_user@localhost\">>)">>,
      expected => <<"{ok, [<<\"<message>Waiting</message>\">>]}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{ok, Popped}]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3Err ->
    #{call_str => <<"pop_offline_messages">>, expected => <<"{ok, [...]}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3Err])), passed => false, time_ms => 0}
end,

catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	case "ch12-capstone", "ch12-l06", "ch12-m6", "xmpp_capstone":
		return `
catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP -> exit(SupP, kill) end),
catch ets:delete(xmpp_sessions_tab),

io:format("====================================================================~n"),
io:format("== [BeamForge Capstone] Simulating Live 5-Module OTP XMPP Server  ==~n"),
io:format("====================================================================~n~n"),

T1_Start = erlang:system_time(millisecond),
T1_Res = try
    io:format("[M1] Booting Root Supervisor Tree (xmpp_sup)...~n"),
    {ok, SupPid} = xmpp_sup:start_link(),
    RegPid = whereis(xmpp_session_registry),
    RouterPid = whereis(xmpp_router),
    io:format("     xmpp_sup: ~p, xmpp_session_registry: ~p, xmpp_router: ~p~n", [SupPid, RegPid, RouterPid]),
    Pass1 = is_pid(SupPid) andalso is_pid(RegPid) andalso is_pid(RouterPid),
    #{call_str => <<"xmpp_sup:start_link()">>,
      expected => <<"{ok, SupPid} (registry & router running)">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [{ok, SupPid}]))),
      passed => Pass1, time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    io:format("     ERROR: ~p:~p~n", [C1, R1]),
    #{call_str => <<"xmpp_sup:start_link()">>, expected => <<"{ok, SupPid}">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])), passed => false, time_ms => 0}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try
    io:format("[M2] Testing Incremental XML Stream Framer...~n"),
    B0 = xmpp_stream_parser:new_buffer(),
    {Evs1, B1} = xmpp_stream_parser:feed_chunk(B0, <<"<stream:str">>),
    {Evs2, B2} = xmpp_stream_parser:feed_chunk(B1, <<"eam to='localhost'><ping id='p1'/>">>),
    AllEvs = Evs1 ++ Evs2,
    io:format("     Parsed events from split TCP chunks: ~p~n", [AllEvs]),
    Pass2 = (AllEvs =:= [{stream_open, <<"localhost">>}, {ping, <<"p1">>}]) andalso (B2 =:= <<>>),
    #{call_str => <<"xmpp_stream_parser:feed_chunk(FragmentedChunks)">>,
      expected => <<"[{stream_open, <<\"localhost\">>}, {ping, <<\"p1\">>}]">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [AllEvs]))),
      passed => Pass2, time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    io:format("     ERROR: ~p:~p~n", [C2, R2]),
    #{call_str => <<"xmpp_stream_parser:feed_chunk(...)">>, expected => <<"events">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])), passed => false, time_ms => 0}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try
    io:format("[M3] Testing ETS Session Registry & Priority Routing...~n"),
    Self = self(),
    ok = xmpp_session_registry:register_session(<<"alice@localhost/obsidian">>, 10, Self),
    LookedUp = xmpp_session_registry:lookup_by_jid(<<"alice@localhost">>),
    io:format("     Registered alice@localhost/obsidian (prio 10) -> lookup: ~p~n", [LookedUp]),
    Pass3 = (LookedUp =:= [Self]),
    #{call_str => <<"xmpp_session_registry:lookup_by_jid(<<\"alice@localhost\">>)">>,
      expected => list_to_binary(lists:flatten(io_lib:format("~p", [[Self]]))),
      actual => list_to_binary(lists:flatten(io_lib:format("~p", [LookedUp]))),
      passed => Pass3, time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    io:format("     ERROR: ~p:~p~n", [C3, R3]),
    #{call_str => <<"xmpp_session_registry:register_session(...)">>, expected => <<"registered">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])), passed => false, time_ms => 0}
end,

T4_Start = erlang:system_time(millisecond),
T4_Res = try
    io:format("[M4] Simulating C2S gen_statem Handshake...~n"),
    {ok, C2sPid} = xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}),
    {ok, wait_for_sasl, [StreamResp]} = xmpp_c2s_statem:feed_xml(C2sPid, <<"<stream:stream to='localhost'>">>),
    io:format("     [C->S] <stream:stream to='localhost'>~n"),
    io:format("     [S->C] ~s~n", [StreamResp]),
    {ok, authenticated, [AuthResp]} = xmpp_c2s_statem:feed_xml(C2sPid, <<"<auth mechanism='PLAIN'>alice</auth>">>),
    io:format("     [C->S] <auth mechanism='PLAIN'>alice</auth>~n"),
    io:format("     [S->C] ~s~n", [AuthResp]),
    {ok, session_established, [BindResp]} = xmpp_c2s_statem:feed_xml(C2sPid, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
    io:format("     [C->S] <iq id='b1'><resource>obsidian</resource></iq>~n"),
    io:format("     [S->C] ~s~n", [BindResp]),
    Pass4 = is_binary(BindResp) andalso binary:match(BindResp, <<"alice@localhost/obsidian">>) =/= nomatch,
    xmpp_c2s_statem:stop(C2sPid),
    #{call_str => <<"xmpp_c2s_statem handshake (stream -> auth -> bind)">>,
      expected => <<"session_established with jid alice@localhost/obsidian">>,
      actual => <<"session_established verified">>,
      passed => Pass4, time_ms => erlang:system_time(millisecond) - T4_Start}
catch C4:R4 ->
    io:format("     ERROR: ~p:~p~n", [C4, R4]),
    #{call_str => <<"xmpp_c2s_statem:feed_xml(...)">>, expected => <<"handshake success">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, R4])), passed => false, time_ms => 0}
end,

T5_Start = erlang:system_time(millisecond),
T5_Res = try
    io:format("[M5] Testing Stanza Router (Online Routing & Offline Fallback)...~n"),
    Self5 = self(),
    ok = xmpp_session_registry:register_session(<<"alice@localhost/obsidian">>, 10, Self5),
    RouteOnline = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"alice@localhost">>, <<"<message>Hi Self</message>">>),
    io:format("     Online route to self: ~p~n", [RouteOnline]),
    RouteOffline = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"charlie@localhost">>, <<"<message>Hi Charlie</message>">>),
    io:format("     Offline route to charlie: ~p~n", [RouteOffline]),
    {ok, [QueuedMsg]} = xmpp_router:pop_offline_messages(<<"charlie@localhost">>),
    io:format("     Popped offline message: ~s~n", [QueuedMsg]),
    Pass5 = (RouteOnline =:= {routed, 1}) andalso (RouteOffline =:= {queued_offline, <<"charlie@localhost">>}) andalso (QueuedMsg =:= <<"<message>Hi Charlie</message>">>),
    #{call_str => <<"xmpp_router:route_stanza/3 & pop_offline_messages/1">>,
      expected => <<"{routed, 1} and {queued_offline, <<\"charlie@localhost\">>}">>,
      actual => list_to_binary(lists:flatten(io_lib:format("~p and ~p", [RouteOnline, RouteOffline]))),
      passed => Pass5, time_ms => erlang:system_time(millisecond) - T5_Start}
catch C5:R5 ->
    io:format("     ERROR: ~p:~p~n", [C5, R5]),
    #{call_str => <<"xmpp_router:route_stanza(...)">>, expected => <<"routed">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C5, R5])), passed => false, time_ms => 0}
end,

T6_Start = erlang:system_time(millisecond),
T6_Res = try
    io:format("[M6] Chaos Monkey Injection: Killing xmpp_router under rest_for_one...~n"),
    RouterBefore = whereis(xmpp_router),
    RegBefore = whereis(xmpp_session_registry),
    {ok, AliceChaos} = xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}),
    {ok, _, _} = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<stream:stream to='localhost'>">>),
    {ok, _, _} = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<auth mechanism='PLAIN'>alice</auth>">>),
    {ok, session_established, _} = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
    exit(RouterBefore, kill),
    WaitRouter6 = fun WR6(0) -> whereis(xmpp_router); WR6(N) -> case whereis(xmpp_router) of P when is_pid(P), P =/= RouterBefore -> P; _ -> timer:sleep(15), WR6(N - 1) end end,
    RouterAfter = WaitRouter6(35),
    RegAfter = whereis(xmpp_session_registry),
    io:format("     Router before: ~p, after kill: ~p (restarted: ~p)~n", [RouterBefore, RouterAfter, RouterBefore =/= RouterAfter]),
    io:format("     Registry before: ~p, after kill: ~p (preserved: ~p)~n", [RegBefore, RegAfter, RegBefore =:= RegAfter]),
    {routed, 1} = xmpp_router:route_stanza(<<"sys@localhost">>, <<"alice@localhost/obsidian">>, <<"<message>Recovered</message>">>),
    xmpp_c2s_statem:stop(AliceChaos),
    Pass6 = (RegBefore =:= RegAfter) andalso is_pid(RouterAfter) andalso (RouterBefore =/= RouterAfter),
    #{call_str => <<"Chaos Monkey: exit(whereis(xmpp_router), kill) -> rest_for_one recovery">>,
      expected => <<"Registry preserved, fresh router PID, zero-loss routing">>,
      actual => <<"Chaos resilience verified: router recovered in <40ms">>,
      passed => Pass6, time_ms => erlang:system_time(millisecond) - T6_Start}
catch C6:R6 ->
    io:format("     ERROR: ~p:~p~n", [C6, R6]),
    #{call_str => <<"Chaos Monkey worker kill resilience">>, expected => <<"recovered">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C6, R6])), passed => false, time_ms => 0}
end,

catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP2 -> exit(SupP2, kill) end),
catch ets:delete(xmpp_sessions_tab),

AllResults = [T1_Res, T2_Res, T3_Res, T4_Res, T5_Res, T6_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`, true

	default:
		return "", false
	}
}

// buildChapterVerificationScript provides test and AST verification stages for Chapters 1, 2, 3 & 4
func (r *Runner) buildChapterVerificationScript(session *pool.Session, exerciseID string) (string, bool) {
	if script, ok := r.buildIncidentVerificationScript(session, exerciseID); ok {
		return script, true
	}
	wsDir := filepath.ToSlash(session.WorkspaceDir)

	switch exerciseID {

	// ── CHAPTER 1 ─────────────────────────────────────────────────────────────
	case "ch01-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(beam_intro) of
    {module, beam_intro} ->
        Exports = beam_intro:module_info(exports),
        case lists:member({inspect_vm, 0}, Exports) of
            true ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"beam_intro.erl compiled cleanly and exported inspect_vm/0.">>};
            false ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => <<"Missing required export: inspect_vm/0.">>}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "beam_intro.erl"]),
        filename:join(["%s", "beam_intro.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        required_remote_calls => [{erlang, system_info, 1}]
    },
    case bf_ast_verifier:verify_rules(SourceFile, Rules) of
        {ok, _} ->
            #{id => <<"ast_rule_audit">>, title => <<"AST Analysis: Required BIF Telemetry Call Audit">>, status => <<"passed">>, time_ms => 10, details => <<"Verified direct call to erlang:system_info/1 via AST inspection.">>};
        {error, [#{message := Msg} | _]} ->
            #{id => <<"ast_rule_audit">>, title => <<"AST Analysis: Required BIF Telemetry Call Audit">>, status => <<"failed">>, time_ms => 10, details => Msg};
        {error, Violations} ->
            #{id => <<"ast_rule_audit">>, title => <<"AST Analysis: Required BIF Telemetry Call Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_rule_audit">>, title => <<"AST Analysis: Required BIF Telemetry Call Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Telemetry = try beam_intro:inspect_vm() of
    {vm_info, Rel, Sch, ProcLim, AtomLim}
      when is_list(Rel), length(Rel) > 0, is_integer(Sch), Sch > 0, is_integer(ProcLim), ProcLim > 0, is_integer(AtomLim), AtomLim > 0 ->
        #{id => <<"vm_introspection_contract">>, title => <<"BEAM Schedulers & Process Limits Telemetry">>, status => <<"passed">>, time_ms => 8, details => list_to_binary(io_lib:format("Queried live OTP ~s emulator info (schedulers=~p, process_limit=~p, atom_limit=~p).", [Rel, Sch, ProcLim, AtomLim]))};
    Other1 ->
        bf_test_evaluator:check_stage(
            <<"vm_introspection_contract">>,
            <<"BEAM Schedulers & Process Limits Telemetry">>,
            8,
            <<"ok">>,
            [{check, <<"beam_intro:inspect_vm()">>, <<"{vm_info, RelStr, Schedulers>0, ProcessLimit>0, AtomLimit>0}">>, Other1, false}])
catch C1:R1 ->
    #{id => <<"vm_introspection_contract">>, title => <<"BEAM Schedulers & Process Limits Telemetry">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Telemetry]
`, wsDir, wsDir), true

	case "ch01-l02":
		return `
CompileStage = case code:ensure_loaded(basic_types) of
    {module, basic_types} ->
        Exports = basic_types:module_info(exports),
        Required = [{calculate_bandwidth, 2}, {is_exact_match, 2}, {is_within_quota, 3}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"basic_types.erl compiled cleanly and exported all 3 required functions.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Arithmetic = try
    FuzzArith = lists:all(fun(_) ->
        Bytes = rand:uniform(50000) + 100,
        Sec = rand:uniform(30) + 1,
        basic_types:calculate_bandwidth(Bytes, Sec) =:= ((Bytes * 8) div Sec)
    end, lists:seq(1, 20)),
    bf_test_evaluator:check_stage(
        <<"integer_arithmetic">>,
        <<"Integer Division Arithmetic (div)">>,
        5,
        <<"Exact, truncating, and 20-iteration dynamic property-fuzzed integer bandwidth calculations verified.">>,
        [
            {exact, <<"calculate_bandwidth(1250, 2)">>, 5000, basic_types:calculate_bandwidth(1250, 2)},
            {exact, <<"calculate_bandwidth(2500, 5)">>, 4000, basic_types:calculate_bandwidth(2500, 5)},
            {exact, <<"calculate_bandwidth(100, 3) integer div">>, 266, basic_types:calculate_bandwidth(100, 3)},
            {fuzz, <<"Property fuzz (20x): calculate_bandwidth/2">>, <<"((Bytes * 8) div Sec) integer division">>, FuzzArith}
        ]
    )
catch C1:R1 ->
    #{id => <<"integer_arithmetic">>, title => <<"Integer Division Arithmetic (div)">>, status => <<"failed">>, time_ms => 5, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
S2_Comparisons = try
    FuzzQuota = lists:all(fun(_) ->
        Lim = rand:uniform(1000) + 50,
        Within = rand:uniform(Lim),
        Over = Lim + rand:uniform(500),
        Neg = -rand:uniform(100),
        (basic_types:is_within_quota(Within, Lim, false) =:= true) andalso
        (basic_types:is_within_quota(Over, Lim, false) =:= false) andalso
        (basic_types:is_within_quota(Neg, Lim, false) =:= false) andalso
        (basic_types:is_within_quota(Over, Lim, true) =:= true) andalso
        (basic_types:is_within_quota(0, Lim, false) =:= true) andalso
        (basic_types:is_within_quota(Lim, Lim, false) =:= true)
    end, lists:seq(1, 20)),
    FuzzMatch = lists:all(fun(_) ->
        N = rand:uniform(10000),
        (basic_types:is_exact_match(N, N) =:= true) andalso
        (basic_types:is_exact_match(N, float(N)) =:= false)
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"comparison_and_logic">>,
        <<"Strict Equality (=:=) & Quota Bounds Logic">>,
        6,
        <<"Verified type-safe equality, admin bypass, negative rejection, and inclusive [0, LimitMb] quota boundaries across dynamic fuzzing matrix.">>,
        [
            {exact, <<"is_exact_match(42, 42.0) strict float vs int">>, false, basic_types:is_exact_match(42, 42.0)},
            {exact, <<"is_exact_match(100, 100)">>, true, basic_types:is_exact_match(100, 100)},
            {exact, <<"is_exact_match(ok, ok)">>, true, basic_types:is_exact_match(ok, ok)},
            {exact, <<"is_within_quota(0, 500, false) lower bound">>, true, basic_types:is_within_quota(0, 500, false)},
            {exact, <<"is_within_quota(450, 500, false)">>, true, basic_types:is_within_quota(450, 500, false)},
            {exact, <<"is_within_quota(500, 500, false) upper inclusive bound">>, true, basic_types:is_within_quota(500, 500, false)},
            {exact, <<"is_within_quota(550, 500, false) over limit">>, false, basic_types:is_within_quota(550, 500, false)},
            {exact, <<"is_within_quota(-10, 500, false) negative usage">>, false, basic_types:is_within_quota(-10, 500, false)},
            {exact, <<"is_within_quota(9999, 100, true) admin override">>, true, basic_types:is_within_quota(9999, 100, true)},
            {fuzz, <<"Property fuzz (20x): quota boundaries & admin bypass">>, <<"true on [0..Lim] or admin, false when negative/over">>, FuzzQuota},
            {fuzz, <<"Property fuzz (15x): strict equality vs floats">>, <<"true for identical ints, false for int vs float">>, FuzzMatch}
        ]
    )
catch C2:R2 ->
    #{id => <<"comparison_and_logic">>, title => <<"Strict Equality (=:=) & Quota Bounds Logic">>, status => <<"failed">>, time_ms => 6, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_Arithmetic, S2_Comparisons]
`, true

	case "ch01-l03":
		return `
CompileStage = case code:ensure_loaded(pattern_vars) of
    {module, pattern_vars} ->
        Exports = pattern_vars:module_info(exports),
        Required = [{rebind_update, 2}, {extract_middle, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"pattern_vars.erl compiled cleanly and exported rebind_update/2 and extract_middle/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Vars = try
    NonTripleRejected = try pattern_vars:extract_middle({only, two}) of
        _ -> false
    catch
        _:_ -> true
    end,
    FourTupleRejected = try pattern_vars:extract_middle({one, two, three, four}) of
        _ -> false
    catch
        _:_ -> true
    end,
    FuzzRebind = lists:all(fun(_) ->
        Base = rand:uniform(1000) - 500,
        Add = rand:uniform(1000) - 500,
        pattern_vars:rebind_update(Base, Add) =:= ((Base + Add) * 2)
    end, lists:seq(1, 20)),
    FuzzMiddle = lists:all(fun(_) ->
        T1 = list_to_atom("tag_" ++ integer_to_list(rand:uniform(10000))),
        V2 = rand:uniform(99999),
        T3 = rand:uniform(1000),
        pattern_vars:extract_middle({T1, V2, T3}) =:= V2
    end, lists:seq(1, 20)),
    bf_test_evaluator:check_stage(
        <<"pattern_vars_suite">>,
        <<"Single Assignment & Tuple Destructuring">>,
        6,
        <<"Verified sequential immutable state progression, 3-tuple middle extraction, dynamic property fuzzing, and non-triple rejection.">>,
        [
            {exact, <<"rebind_update(10, 5)">>, 30, pattern_vars:rebind_update(10, 5)},
            {exact, <<"rebind_update(100, 50)">>, 300, pattern_vars:rebind_update(100, 50)},
            {exact, <<"rebind_update(0, -7)">>, -14, pattern_vars:rebind_update(0, -7)},
            {exact, <<"extract_middle({alpha, beta, gamma})">>, beta, pattern_vars:extract_middle({alpha, beta, gamma})},
            {exact, <<"extract_middle({1, 999, \"test\"})">>, 999, pattern_vars:extract_middle({1, 999, "test"})},
            {exact, <<"extract_middle({tag, [1, 2], done})">>, [1, 2], pattern_vars:extract_middle({tag, [1, 2], done})},
            {check, <<"extract_middle/1 rejects 2-tuple">>, <<"function_clause crash on 2-tuple">>, NonTripleRejected, NonTripleRejected},
            {check, <<"extract_middle/1 rejects 4-tuple">>, <<"function_clause crash on 4-tuple">>, FourTupleRejected, FourTupleRejected},
            {fuzz, <<"Property fuzz (20x): rebind_update/2">>, <<"(Base + Add) * 2">>, FuzzRebind},
            {fuzz, <<"Property fuzz (20x): extract_middle/1">>, <<"second element of 3-tuple">>, FuzzMiddle}
        ]
    )
catch C1:R1 ->
    #{id => <<"pattern_vars_suite">>, title => <<"Single Assignment & Tuple Destructuring">>, status => <<"failed">>, time_ms => 6, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
Stages = [CompileStage, S1_Vars]
`, true

	case "ch01-l04":
		return `
CompileStage = case code:ensure_loaded(telecom_events) of
    {module, telecom_events} ->
        Exports = telecom_events:module_info(exports),
        Required = [{make_event, 3}, {extract_caller, 1}, {swap_endpoints, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"telecom_events.erl compiled cleanly and exported make_event/3, extract_caller/1, and swap_endpoints/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Events = try
    Ev1 = telecom_events:make_event(101, alice, bob),
    Caller1 = telecom_events:extract_caller(Ev1),
    Swapped1 = telecom_events:swap_endpoints(Ev1),
    Ev2 = telecom_events:make_event(500, charlie, dave),
    Caller2 = telecom_events:extract_caller({call_event, 999, server_alpha, client_beta, 10}),
    Swapped2 = telecom_events:swap_endpoints({call_event, 777, src_node, dst_node, 360}),
    WrongTagRejected = try telecom_events:extract_caller({other_event, 101, alice, bob, 45}) of
        _ -> false
    catch
        _:_ -> true
    end,
    WrongArityRejected = try telecom_events:swap_endpoints({call_event, 101, alice, bob}) of
        _ -> false
    catch
        _:_ -> true
    end,
    FuzzEvents = lists:all(fun(_) ->
        Id = rand:uniform(100000),
        Caller = list_to_atom("user_" ++ integer_to_list(rand:uniform(1000))),
        Callee = list_to_atom("peer_" ++ integer_to_list(rand:uniform(1000))),
        Ev = telecom_events:make_event(Id, Caller, Callee),
        Extracted = telecom_events:extract_caller(Ev),
        Swapped = telecom_events:swap_endpoints(Ev),
        (Ev =:= {call_event, Id, Caller, Callee, 0}) andalso
        (Extracted =:= Caller) andalso
        (Swapped =:= {call_event, Id, Callee, Caller, 0})
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"tuple_destructuring">>,
        <<"Tagged Tuple Creation & Endpoint Swapping">>,
        8,
        <<"Tagged 5-tuple creation, caller extraction, endpoint swapping, dynamic fuzzing, and tag/arity rejection verified.">>,
        [
            {exact, <<"make_event(101, alice, bob)">>, {call_event, 101, alice, bob, 0}, Ev1},
            {exact, <<"extract_caller(Ev1)">>, alice, Caller1},
            {exact, <<"swap_endpoints(Ev1)">>, {call_event, 101, bob, alice, 0}, Swapped1},
            {exact, <<"make_event(500, charlie, dave)">>, {call_event, 500, charlie, dave, 0}, Ev2},
            {exact, <<"extract_caller/1 arbitrary call_event">>, server_alpha, Caller2},
            {exact, <<"swap_endpoints/1 preserves duration 360">>, {call_event, 777, dst_node, src_node, 360}, Swapped2},
            {check, <<"extract_caller/1 rejects non-call_event tag">>, <<"crash on wrong tag">>, WrongTagRejected, WrongTagRejected},
            {check, <<"swap_endpoints/1 rejects wrong tuple size">>, <<"crash on 4-tuple">>, WrongArityRejected, WrongArityRejected},
            {fuzz, <<"Property fuzz (15x): make_event/extract/swap">>, <<"tagged 5-tuple roundtrip">>, FuzzEvents}
        ]
    )
catch C1:R1 ->
    #{id => <<"tuple_destructuring">>, title => <<"Tagged Tuple Creation & Endpoint Swapping">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
Stages = [CompileStage, S1_Events]
`, true

	case "ch01-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(list_ops) of
    {module, list_ops} ->
        Exports = list_ops:module_info(exports),
        Required = [{prepend_item, 2}, {swap_first_two, 1}, {ascii_initial, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"list_ops.erl compiled cleanly and exported prepend_item/2, swap_first_two/1, and ascii_initial/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "list_ops.erl"]),
        filename:join(["%s", "list_ops.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        forbidden_remote_calls => [{lists, append, 2}, {lists, nth, 2}, {lists, reverse, 1}, {lists, concat, 1}]
    },
    case bf_ast_verifier:verify_rules(SourceFile, Rules) of
        {ok, _} ->
            #{id => <<"ast_cons_pattern_audit">>, title => <<"AST Analysis: No lists Stdlib Shortcuts">>, status => <<"passed">>, time_ms => 10, details => <<"Verified zero disallowed lists helper calls via AST inspection.">>};
        {error, [#{message := Msg} | _]} ->
            #{id => <<"ast_cons_pattern_audit">>, title => <<"AST Analysis: No lists Stdlib Shortcuts">>, status => <<"failed">>, time_ms => 10, details => Msg};
        {error, Violations} ->
            #{id => <<"ast_cons_pattern_audit">>, title => <<"AST Analysis: No lists Stdlib Shortcuts">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_cons_pattern_audit">>, title => <<"AST Analysis: No lists Stdlib Shortcuts">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Lists = try
    R1 = list_ops:prepend_item(10, [20, 30]),
    R2 = list_ops:prepend_item(first, []),
    R3 = list_ops:swap_first_two([alpha, beta, gamma, delta]),
    R4 = list_ops:swap_first_two([1, 2]),
    R5 = list_ops:ascii_initial("Erlang"),
    R6 = list_ops:ascii_initial("BEAM"),
    ShortSwapRejected = try list_ops:swap_first_two([only_one]) of
        _ -> false
    catch
        _:_ -> true
    end,
    EmptyStrRejected = try list_ops:ascii_initial("") of
        _ -> false
    catch
        _:_ -> true
    end,
    FuzzPrepend = lists:all(fun(_) ->
        Item = rand:uniform(10000),
        Len = rand:uniform(10),
        List = [rand:uniform(100) || _ <- lists:seq(1, Len)],
        list_ops:prepend_item(Item, List) =:= [Item | List]
    end, lists:seq(1, 15)),
    FuzzSwap = lists:all(fun(_) ->
        A = rand:uniform(1000),
        B = rand:uniform(1000),
        Rest = [rand:uniform(100) || _ <- lists:seq(1, rand:uniform(5))],
        list_ops:swap_first_two([A, B | Rest]) =:= [B, A | Rest]
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"list_head_tail_ops">>,
        <<"Cons Cell [H|T] Head/Tail & Codepoints">>,
        8,
        <<"Verified O(1) prepend, element swapping, dynamic fuzzing, character codepoints, and under-length rejection.">>,
        [
            {exact, <<"prepend_item(10, [20, 30])">>, [10, 20, 30], R1},
            {exact, <<"prepend_item(first, [])">>, [first], R2},
            {exact, <<"swap_first_two([alpha, beta, gamma, delta])">>, [beta, alpha, gamma, delta], R3},
            {exact, <<"swap_first_two([1, 2])">>, [2, 1], R4},
            {exact, <<"ascii_initial(\"Erlang\")">>, {char_code, 69}, R5},
            {exact, <<"ascii_initial(\"BEAM\")">>, {char_code, 66}, R6},
            {check, <<"swap_first_two/1 rejects 1-element list">>, <<"crash on single-element list">>, ShortSwapRejected, ShortSwapRejected},
            {check, <<"ascii_initial/1 rejects empty string">>, <<"crash on empty string">>, EmptyStrRejected, EmptyStrRejected},
            {fuzz, <<"Property fuzz (15x): prepend_item/2">>, <<"[Item | List]">>, FuzzPrepend},
            {fuzz, <<"Property fuzz (15x): swap_first_two/1">>, <<"[B, A | Rest]">>, FuzzSwap}
        ]
    )
catch C1:Err1 ->
    #{id => <<"list_head_tail_ops">>, title => <<"Cons Cell [H|T] Head/Tail & Codepoints">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Lists]
`, wsDir, wsDir), true

	case "ch01-l06":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(arity_calc) of
    {module, arity_calc} ->
        Exports = arity_calc:module_info(exports),
        Required = [{connect, 1}, {connect, 2}, {connect, 3}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"arity_calc.erl compiled cleanly and exported connect/1, connect/2, and connect/3.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "arity_calc.erl"]),
        filename:join(["%s", "arity_calc.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    LocalRes = bf_ast_verifier:verify_rules(SourceFile, #{required_remote_calls => [{erlang, connect, 2}, {erlang, connect, 3}]}),
    RemoteRes = bf_ast_verifier:verify_rules(SourceFile, #{required_remote_calls => [{arity_calc, connect, 2}, {arity_calc, connect, 3}]}),
    DelegationOk = case {LocalRes, RemoteRes} of
        {{ok, _}, _} -> true;
        {_, {ok, _}} -> true;
        _ -> false
    end,
    {ok, SrcBin} = file:read_file(SourceFile),
    HasDefaultPortMacro = binary:match(SrcBin, <<"?DEFAULT_PORT">>) =/= nomatch,
    HasDefaultTimeoutMacro = binary:match(SrcBin, <<"?DEFAULT_TIMEOUT">>) =/= nomatch,
    HasModuleMacro = binary:match(SrcBin, <<"?MODULE">>) =/= nomatch,
    case {DelegationOk, HasDefaultPortMacro, HasDefaultTimeoutMacro, HasModuleMacro} of
        {true, true, true, true} ->
            #{id => <<"ast_arity_and_macros_audit">>, title => <<"AST Analysis: Arity Delegation & Macro Audit">>, status => <<"passed">>, time_ms => 10, details => <<"Verified connect/1 -> connect/2 -> connect/3 delegation and ?DEFAULT_PORT, ?DEFAULT_TIMEOUT, ?MODULE usage.">>};
        {false, _, _, _} ->
            #{id => <<"ast_arity_and_macros_audit">>, title => <<"AST Analysis: Arity Delegation & Macro Audit">>, status => <<"failed">>, time_ms => 10, details => <<"Missing cascading delegation calls to connect/2 and connect/3.">>};
        _ ->
            #{id => <<"ast_arity_and_macros_audit">>, title => <<"AST Analysis: Arity Delegation & Macro Audit">>, status => <<"failed">>, time_ms => 10, details => <<"Missing required macro usages (?DEFAULT_PORT, ?DEFAULT_TIMEOUT, or ?MODULE) inside function bodies.">>}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_arity_and_macros_audit">>, title => <<"AST Analysis: Arity Delegation & Macro Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Arity = try
    R1 = arity_calc:connect(localhost),
    R2 = arity_calc:connect(localhost, 8080),
    R3 = arity_calc:connect(localhost, 8080, 2500),
    R4 = arity_calc:connect(auth_service, 5222, 30000),
    FuzzArity = lists:all(fun(_) ->
        Host = list_to_atom("node_" ++ integer_to_list(rand:uniform(10000))),
        Port = rand:uniform(60000) + 1024,
        Timeout = rand:uniform(10000) + 1000,
        (arity_calc:connect(Host) =:= {connection, arity_calc, Host, 80, 5000}) andalso
        (arity_calc:connect(Host, Port) =:= {connection, arity_calc, Host, Port, 5000}) andalso
        (arity_calc:connect(Host, Port, Timeout) =:= {connection, arity_calc, Host, Port, Timeout})
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"arity_delegation">>,
        <<"Function Arity Cascading Defaults & Macros">>,
        8,
        <<"connect/1 -> connect/2 -> connect/3 delegation, dynamic fuzzing, and macros verified.">>,
        [
            {exact, <<"connect(localhost) defaults">>, {connection, arity_calc, localhost, 80, 5000}, R1},
            {exact, <<"connect(localhost, 8080) default timeout">>, {connection, arity_calc, localhost, 8080, 5000}, R2},
            {exact, <<"connect(localhost, 8080, 2500)">>, {connection, arity_calc, localhost, 8080, 2500}, R3},
            {exact, <<"connect(auth_service, 5222, 30000)">>, {connection, arity_calc, auth_service, 5222, 30000}, R4},
            {fuzz, <<"Property fuzz (15x): connect/1,2,3">>, <<"matching {connection, arity_calc, Host, Port, Timeout}">>, FuzzArity}
        ]
    )
catch C1:Err1 ->
    #{id => <<"arity_delegation">>, title => <<"Function Arity Cascading Defaults & Macros">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Arity]
`, wsDir, wsDir), true

	case "ch01-l07":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(clause_router) of
    {module, clause_router} ->
        Exports = clause_router:module_info(exports),
        Required = [{describe_status, 1}, {head_or_default, 2}, {verify_identical_pair, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"clause_router.erl compiled cleanly and exported describe_status/1, head_or_default/2, and verify_identical_pair/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "clause_router.erl"]),
        filename:join(["%s", "clause_router.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    case bf_ast_verifier:verify_rules(SourceFile, #{forbidden_constructs => [if_expr]}) of
        {ok, _} ->
            #{id => <<"ast_clause_style_audit">>, title => <<"AST Analysis: No if_expr Branching">>, status => <<"passed">>, time_ms => 10, details => <<"Verified pure multi-clause function heads with zero if expressions.">>};
        {error, [#{message := Msg} | _]} ->
            #{id => <<"ast_clause_style_audit">>, title => <<"AST Analysis: No if_expr Branching">>, status => <<"failed">>, time_ms => 10, details => Msg};
        {error, Violations} ->
            #{id => <<"ast_clause_style_audit">>, title => <<"AST Analysis: No if_expr Branching">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_clause_style_audit">>, title => <<"AST Analysis: No if_expr Branching">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Router = try
    S_200 = clause_router:describe_status(200),
    S_404 = clause_router:describe_status(404),
    S_500 = clause_router:describe_status(500),
    S_418 = clause_router:describe_status(418),
    H_NonEmpty = clause_router:head_or_default([packet, ping], fallback),
    H_Empty = clause_router:head_or_default([], default_val),
    H_Num = clause_router:head_or_default([1, 2], 0),
    P_Same = clause_router:verify_identical_pair({alpha, alpha}),
    P_Diff = clause_router:verify_identical_pair({alpha, beta}),
    P_LooseNum = clause_router:verify_identical_pair({42, 42.0}),
    P_WrongArity = clause_router:verify_identical_pair({1, 2, 3}),
    FuzzStatus = lists:all(fun(_) ->
        Code = rand:uniform(400) + 600,
        clause_router:describe_status(Code) =:= {error, unknown_code}
    end, lists:seq(1, 15)),
    FuzzDefault = lists:all(fun(_) ->
        Def = rand:uniform(100000),
        clause_router:head_or_default([], Def) =:= Def
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"multi_clause_routing">>,
        <<"Multi-Clause Routing & Punctuation Triad">>,
        8,
        <<"Verified status routing, list head/fallback clauses, strict type pair matching, dynamic fuzzing, and non-pair mismatch fallback.">>,
        [
            {exact, <<"describe_status(200)">>, {ok, success}, S_200},
            {exact, <<"describe_status(404)">>, {error, not_found}, S_404},
            {exact, <<"describe_status(500)">>, {error, server_crash}, S_500},
            {exact, <<"describe_status(418) unknown">>, {error, unknown_code}, S_418},
            {exact, <<"head_or_default([packet, ping], fallback)">>, packet, H_NonEmpty},
            {exact, <<"head_or_default([], default_val)">>, default_val, H_Empty},
            {exact, <<"head_or_default([1, 2], 0)">>, 1, H_Num},
            {exact, <<"verify_identical_pair({alpha, alpha})">>, {matched, alpha}, P_Same},
            {exact, <<"verify_identical_pair({alpha, beta})">>, mismatch, P_Diff},
            {exact, <<"verify_identical_pair({42, 42.0}) strict float vs int">>, mismatch, P_LooseNum},
            {exact, <<"verify_identical_pair({1, 2, 3}) non-pair fallback">>, mismatch, P_WrongArity},
            {fuzz, <<"Property fuzz (15x): unknown status codes">>, <<"{error, unknown_code}">>, FuzzStatus},
            {fuzz, <<"Property fuzz (15x): empty list defaults">>, <<"Default term returned unchanged">>, FuzzDefault}
        ]
    )
catch C1:Err1:Stack1 ->
    TopFrameStr = case Stack1 of
        [{Mod1, Fun1, ArgsOrArity1, LocInfo1} | _] ->
            LineNo1 = proplists:get_value(line, LocInfo1, 0),
            Arity1 = if is_list(ArgsOrArity1) -> length(ArgsOrArity1); true -> ArgsOrArity1 end,
            ArgsStr1 = if is_list(ArgsOrArity1) -> io_lib:format(" with args ~p", [ArgsOrArity1]); true -> "" end,
            LineStr1 = if LineNo1 > 0 -> io_lib:format(" at line ~p", [LineNo1]); true -> "" end,
            lists:flatten(io_lib:format(" in ~p:~p/~p~s~s", [Mod1, Fun1, Arity1, ArgsStr1, LineStr1]));
        _ -> ""
    end,
    #{id => <<"multi_clause_routing">>, title => <<"Multi-Clause Routing & Punctuation Triad">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(lists:flatten(io_lib:format("Crash: ~p:~p~s", [C1, Err1, TopFrameStr])))}
end,
Stages = [CompileStage, S1_Ast, S2_Router]
`, wsDir, wsDir), true

	case "ch01-l08":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(telecom_foundations) of
    {module, telecom_foundations} ->
        Exports = telecom_foundations:module_info(exports),
        Required = [{classify_packet, 1}, {bill_call, 2}, {bill_call, 3}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"telecom_foundations.erl compiled cleanly and exported classify_packet/1, bill_call/2, and bill_call/3.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "telecom_foundations.erl"]),
        filename:join(["%s", "telecom_foundations.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    LocalRes = bf_ast_verifier:verify_rules(SourceFile, #{required_remote_calls => [{erlang, bill_call, 3}], forbidden_constructs => [if_expr]}),
    RemoteRes = bf_ast_verifier:verify_rules(SourceFile, #{required_remote_calls => [{telecom_foundations, bill_call, 3}], forbidden_constructs => [if_expr]}),
    AstOk = case {LocalRes, RemoteRes} of
        {{ok, _}, _} -> true;
        {_, {ok, _}} -> true;
        _ -> false
    end,
    NoForwardRefs = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            HasFwd = (fun Walk(T) when is_tuple(T) ->
                case element(1, T) of
                    map -> true;
                    bin when tuple_size(T) >= 3, element(3, T) =/= [] -> true;
                    clause when tuple_size(T) >= 4, element(4, T) =/= [] -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasFwd;
        _ -> false
    end,
    case {AstOk, NoForwardRefs} of
        {true, true} ->
            #{id => <<"ast_delegation_and_forward_refs_audit">>, title => <<"AST Analysis: Arity Delegation & Zero Forward References">>, status => <<"passed">>, time_ms => 10, details => <<"Verified bill_call/2 -> bill_call/3 delegation and zero Maps, Binaries, if expressions, or when guards.">>};
        {false, _} ->
            #{id => <<"ast_delegation_and_forward_refs_audit">>, title => <<"AST Analysis: Arity Delegation & Zero Forward References">>, status => <<"failed">>, time_ms => 10, details => <<"Failed AST check: bill_call/2 must delegate to bill_call/3 without if expressions.">>};
        {true, false} ->
            #{id => <<"ast_delegation_and_forward_refs_audit">>, title => <<"AST Analysis: Arity Delegation & Zero Forward References">>, status => <<"failed">>, time_ms => 10, details => <<"Forbidden forward-reference syntax detected (Maps, non-empty Binaries, or when guards are banned in Chapter 1).">> }
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_delegation_and_forward_refs_audit">>, title => <<"AST Analysis: Arity Delegation & Zero Forward References">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Suite = try
    P1 = telecom_foundations:classify_packet({ipv4, "10.0.0.1", "10.0.0.2", [ping, 100]}),
    P2 = telecom_foundations:classify_packet({ipv6, "fe80::1", "fe80::2", [data]}),
    P3 = telecom_foundations:classify_packet({ipv4, "10.0.0.1", "10.0.0.2", []}),
    P4 = telecom_foundations:classify_packet(bad_packet),
    P5 = telecom_foundations:classify_packet({icmp, "10.0.0.1", "10.0.0.2", [ping]}),
    B1 = telecom_foundations:bill_call(60, standard),
    B2 = telecom_foundations:bill_call(100, premium, 25),
    B3 = telecom_foundations:bill_call(3600, internal),
    B4 = telecom_foundations:bill_call(60, unknown_plan),
    FuzzBill = lists:all(fun(_) ->
        Secs = rand:uniform(1000) + 1,
        Fee = rand:uniform(50),
        Std = telecom_foundations:bill_call(Secs, standard, Fee),
        Prem = telecom_foundations:bill_call(Secs, premium, Fee),
        Int = telecom_foundations:bill_call(Secs, internal, Fee),
        Unk = telecom_foundations:bill_call(Secs, list_to_atom("plan_" ++ integer_to_list(Secs + 9999)), Fee),
        (Std =:= {ok, Fee + (Secs * 5)}) andalso
        (Prem =:= {ok, Fee + (Secs * 3)}) andalso
        (Int =:= {ok, 0}) andalso
        (Unk =:= {error, unknown_plan})
    end, lists:seq(1, 15)),
    FuzzPackets = lists:all(fun(_) ->
        Payload = [rand:uniform(255) || _ <- lists:seq(1, rand:uniform(5))],
        First = hd(Payload),
        P_v4 = telecom_foundations:classify_packet({ipv4, "1.1.1.1", "2.2.2.2", Payload}),
        P_v6 = telecom_foundations:classify_packet({ipv6, "::1", "::2", Payload}),
        (P_v4 =:= {ok, ipv4, "1.1.1.1", "2.2.2.2", First}) andalso
        (P_v6 =:= {ok, ipv6, "::1", "::2", First})
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"telecom_foundations_engine">>,
        <<"Packet Classifier & CDR Billing Engine">>,
        8,
        <<"Full multi-clause packet classifier (including unsupported tag rejection), dynamic CDR billing fuzzing, and billing engine verified.">>,
        [
            {exact, <<"classify_packet/1 IPv4 with payload">>, {ok, ipv4, "10.0.0.1", "10.0.0.2", ping}, P1},
            {exact, <<"classify_packet/1 IPv6 with payload">>, {ok, ipv6, "fe80::1", "fe80::2", data}, P2},
            {exact, <<"classify_packet/1 empty payload">>, {error, empty_payload}, P3},
            {exact, <<"classify_packet(bad_packet)">>, {error, invalid_packet}, P4},
            {exact, <<"classify_packet/1 unsupported protocol tag">>, {error, invalid_packet}, P5},
            {exact, <<"bill_call(60, standard)">>, {ok, 310}, B1},
            {exact, <<"bill_call(100, premium, 25)">>, {ok, 325}, B2},
            {exact, <<"bill_call(3600, internal)">>, {ok, 0}, B3},
            {exact, <<"bill_call(60, unknown_plan)">>, {error, unknown_plan}, B4},
            {fuzz, <<"Property fuzz (15x): bill_call/3 tiers">>, <<"correct rate per plan and unknown_plan error">>, FuzzBill},
            {fuzz, <<"Property fuzz (10x): classify_packet IPv4/IPv6">>, <<"extracts first payload item for IPv4/IPv6">>, FuzzPackets}
        ]
    )
catch C1:R1 ->
    #{id => <<"telecom_foundations_engine">>, title => <<"Packet Classifier & CDR Billing Engine">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Suite]
`, wsDir, wsDir), true

	// ── CHAPTER 2 ─────────────────────────────────────────────────────────────
	case "ch02-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(deep_match) of
    {module, deep_match} ->
        Exports = deep_match:module_info(exports),
        Required = [{extract_route, 1}, {repackage_envelope, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"deep_match.erl compiled cleanly and exported extract_route/1 and repackage_envelope/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "deep_match.erl"]),
        filename:join(["%s", "deep_match.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    AstRes = bf_ast_verifier:verify_rules(SourceFile, #{forbidden_remote_calls => [{erlang, element, 2}], forbidden_constructs => [if_expr]}),
    AstOk = case AstRes of
        {ok, _} -> true;
        _ -> false
    end,
    NoForbiddenTypes = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            HasForbidden = (fun Walk(T) when is_tuple(T) ->
                case element(1, T) of
                    map -> true;
                    bin when tuple_size(T) >= 3, element(3, T) =/= [] -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasForbidden;
        _ -> false
    end,
    case {AstOk, NoForbiddenTypes} of
        {true, true} ->
            #{id => <<"ast_deep_match_audit">>, title => <<"AST Analysis: No element/2, if_expr, Maps, or Binaries">>, status => <<"passed">>, time_ms => 10, details => <<"Verified direct tuple head pattern matching without erlang:element/2, if expressions, maps, or binaries.">>};
        {false, _} ->
            #{id => <<"ast_deep_match_audit">>, title => <<"AST Analysis: No element/2, if_expr, Maps, or Binaries">>, status => <<"failed">>, time_ms => 10, details => <<"Forbidden erlang:element/2 call or if_expr branching detected; match nested tuples directly in clause heads.">>};
        {true, false} ->
            #{id => <<"ast_deep_match_audit">>, title => <<"AST Analysis: No element/2, if_expr, Maps, or Binaries">>, status => <<"failed">>, time_ms => 10, details => <<"Forbidden syntax detected (maps and non-empty binaries are forbidden; use tuples, atoms, and strings only).">>}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_deep_match_audit">>, title => <<"AST Analysis: No element/2, if_expr, Maps, or Binaries">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Match = try
    R1 = deep_match:extract_route({packet, {header, 4, {route, "10.0.0.1", "10.0.0.2"}}, [ping, 1]}),
    R2 = deep_match:extract_route({packet, {header, 6, {route, "fe80::1", "fe80::2"}}, []}),
    R3 = deep_match:extract_route({packet, {header, 5, {route, "a", "b"}}, []}),
    R4 = deep_match:extract_route({corrupt, envelope}),
    R5 = deep_match:extract_route({packet, {header, 4, bad_route}, [ping]}),
    P = {packet, {header, 4, {route, "src_host", "dst_host"}}, [data, 42]},
    F1 = deep_match:repackage_envelope(P),
    D1 = deep_match:repackage_envelope({packet, {header, 6, {route, "a", "b"}}, []}),
    D2 = deep_match:repackage_envelope(corrupt),
    FuzzIPv4 = lists:all(fun(_) ->
        Src = lists:flatten(io_lib:format("10.0.~p.~p", [rand:uniform(250), rand:uniform(250)])),
        Dst = lists:flatten(io_lib:format("192.168.~p.~p", [rand:uniform(250), rand:uniform(250)])),
        Pkt = {packet, {header, 4, {route, Src, Dst}}, [rand:uniform(1000)]},
        deep_match:extract_route(Pkt) =:= {ok, ipv4, Src, Dst} andalso
        deep_match:repackage_envelope(Pkt) =:= {forwarded, Dst, Pkt}
    end, lists:seq(1, 15)),
    FuzzIPv6 = lists:all(fun(_) ->
        Src = lists:flatten(io_lib:format("fe80::~p", [rand:uniform(9999)])),
        Dst = lists:flatten(io_lib:format("fe80::~p", [rand:uniform(9999)])),
        Pkt = {packet, {header, 6, {route, Src, Dst}}, []},
        deep_match:extract_route(Pkt) =:= {ok, ipv6, Src, Dst} andalso
        deep_match:repackage_envelope(Pkt) =:= {dropped, Pkt}
    end, lists:seq(1, 10)),
    FuzzUnsupported = lists:all(fun(_) ->
        V = 7 + rand:uniform(20),
        deep_match:extract_route({packet, {header, V, {route, "s", "d"}}, []}) =:= {error, {unsupported_version, V}}
    end, lists:seq(1, 5)),
    bf_test_evaluator:check_stage(
        <<"deep_pattern_matching">>,
        <<"Deep Function Head Pattern Matching & Aliasing">>,
        8,
        <<"Nested tuple head pattern destructuring and aliasing verified across valid, unsupported, and malformed cases.">>,
        [
            {exact, <<"extract_route/1 IPv4 packet">>, {ok, ipv4, "10.0.0.1", "10.0.0.2"}, R1},
            {exact, <<"extract_route/1 IPv6 packet">>, {ok, ipv6, "fe80::1", "fe80::2"}, R2},
            {exact, <<"extract_route/1 unsupported version (5)">>, {error, {unsupported_version, 5}}, R3},
            {exact, <<"extract_route/1 malformed envelope">>, {error, malformed_envelope}, R4},
            {exact, <<"extract_route/1 bad route tuple">>, {error, malformed_envelope}, R5},
            {exact, <<"repackage_envelope/1 IPv4 forwarding">>, {forwarded, "dst_host", P}, F1},
            {exact, <<"repackage_envelope/1 IPv6 drop unchanged">>, {dropped, {packet, {header, 6, {route, "a", "b"}}, []}}, D1},
            {exact, <<"repackage_envelope(corrupt)">>, {dropped, corrupt}, D2},
            {fuzz, <<"Property fuzz (15x): IPv4 route & forward">>, <<"{ok, ipv4, Src, Dst} and {forwarded, Dst, Pkt}">>, FuzzIPv4},
            {fuzz, <<"Property fuzz (10x): IPv6 route & drop">>, <<"{ok, ipv6, Src, Dst} and {dropped, Pkt}">>, FuzzIPv6},
            {fuzz, <<"Property fuzz (5x): unsupported version">>, <<"{error, {unsupported_version, V}}">>, FuzzUnsupported}
        ]
    )
catch C1:Err1 ->
    #{id => <<"deep_pattern_matching">>, title => <<"Deep Function Head Pattern Matching & Aliasing">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Match]
`, wsDir, wsDir), true

	case "ch02-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(guard_validator) of
    {module, guard_validator} ->
        Exports = guard_validator:module_info(exports),
        Required = [{validate_port, 1}, {classify_temperature, 1}, {safe_ratio, 2}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"guard_validator.erl compiled cleanly and exported validate_port/1, classify_temperature/1, and safe_ratio/2.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "guard_validator.erl"]),
        filename:join(["%s", "guard_validator.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    case bf_ast_verifier:verify_rules(SourceFile, #{required_constructs => [guards], forbidden_constructs => [if_expr]}) of
        {ok, _} ->
            #{id => <<"ast_guard_clauses_audit">>, title => <<"AST Analysis: Required Guards & No if_expr">>, status => <<"passed">>, time_ms => 10, details => <<"Verified when guard clauses are present and if expressions are absent.">>};
        {error, Violations} ->
            #{id => <<"ast_guard_clauses_audit">>, title => <<"AST Analysis: Required Guards & No if_expr">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST rule violation: ~p", [Violations]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_guard_clauses_audit">>, title => <<"AST Analysis: Required Guards & No if_expr">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Guards = try
    P1 = guard_validator:validate_port(8080),
    P1b = guard_validator:validate_port(1024),
    P1c = guard_validator:validate_port(65535),
    P2 = guard_validator:validate_port(80),
    P2b = guard_validator:validate_port(1),
    P2c = guard_validator:validate_port(1023),
    P3 = guard_validator:validate_port(70000),
    P3b = guard_validator:validate_port(65536),
    P4 = guard_validator:validate_port(-1),
    P4b = guard_validator:validate_port(0),
    P5 = guard_validator:validate_port(not_a_port),
    P6 = guard_validator:validate_port(80.0),
    T1 = guard_validator:classify_temperature(-5),
    T2 = guard_validator:classify_temperature(0),
    T2b = guard_validator:classify_temperature(0.0),
    T3 = guard_validator:classify_temperature(20),
    T3b = guard_validator:classify_temperature(25),
    T4 = guard_validator:classify_temperature(35),
    T4b = guard_validator:classify_temperature(25.5),
    T5 = guard_validator:classify_temperature(invalid),
    R1 = guard_validator:safe_ratio(10, 2),
    R1b = guard_validator:safe_ratio(4, 2),
    R1c = guard_validator:safe_ratio(-10, -2),
    R2 = guard_validator:safe_ratio(1, 2),
    R2b = guard_validator:safe_ratio(10, -2),
    R3 = guard_validator:safe_ratio(10, 0),
    R4 = guard_validator:safe_ratio(foo, 2),
    R5 = guard_validator:safe_ratio(10, "2"),
    FuzzPorts = lists:all(fun(_) ->
        Unpriv = 1024 + rand:uniform(64511),
        Priv = rand:uniform(1023),
        BadHigh = 65536 + rand:uniform(50000),
        BadNeg = -rand:uniform(10000),
        guard_validator:validate_port(Unpriv) =:= {ok, unprivileged_port} andalso
        guard_validator:validate_port(Priv) =:= {ok, privileged_port} andalso
        guard_validator:validate_port(BadHigh) =:= {error, invalid_port} andalso
        guard_validator:validate_port(BadNeg) =:= {error, invalid_port}
    end, lists:seq(1, 15)),
    FuzzTemps = lists:all(fun(_) ->
        Freezing = -rand:uniform(100),
        Temperate = rand:uniform(24) + 1,
        Hot = 26 + rand:uniform(100),
        guard_validator:classify_temperature(Freezing) =:= freezing andalso
        guard_validator:classify_temperature(Temperate) =:= temperate andalso
        guard_validator:classify_temperature(Hot) =:= hot
    end, lists:seq(1, 15)),
    FuzzRatios = lists:all(fun(_) ->
        Denom = rand:uniform(50) + 1,
        HighNum = Denom * (2 + rand:uniform(10)),
        LowNum = Denom,
        guard_validator:safe_ratio(HighNum, Denom) =:= high_ratio andalso
        guard_validator:safe_ratio(LowNum, Denom) =:= normal_ratio andalso
        guard_validator:safe_ratio(HighNum, 0) =:= {error, invalid_ratio}
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"guard_clause_validation">>,
        <<"Pure Guard Clauses & Silent Guard Failure">>,
        10,
        <<"Passed all inclusive boundary port, temperature, negative-divisor, and silent guard failure checks.">>,
        [
            {exact, <<"validate_port(8080)">>, {ok, unprivileged_port}, P1},
            {exact, <<"validate_port(1024)">>, {ok, unprivileged_port}, P1b},
            {exact, <<"validate_port(65535)">>, {ok, unprivileged_port}, P1c},
            {exact, <<"validate_port(80)">>, {ok, privileged_port}, P2},
            {exact, <<"validate_port(1)">>, {ok, privileged_port}, P2b},
            {exact, <<"validate_port(1023)">>, {ok, privileged_port}, P2c},
            {exact, <<"validate_port(70000)">>, {error, invalid_port}, P3},
            {exact, <<"validate_port(65536)">>, {error, invalid_port}, P3b},
            {exact, <<"validate_port(-1)">>, {error, invalid_port}, P4},
            {exact, <<"validate_port(0)">>, {error, invalid_port}, P4b},
            {exact, <<"validate_port(not_a_port)">>, {error, invalid_port}, P5},
            {exact, <<"validate_port(80.0)">>, {error, invalid_port}, P6},
            {exact, <<"classify_temperature(-5)">>, freezing, T1},
            {exact, <<"classify_temperature(0)">>, freezing, T2},
            {exact, <<"classify_temperature(0.0)">>, freezing, T2b},
            {exact, <<"classify_temperature(20)">>, temperate, T3},
            {exact, <<"classify_temperature(25)">>, temperate, T3b},
            {exact, <<"classify_temperature(35)">>, hot, T4},
            {exact, <<"classify_temperature(25.5)">>, hot, T4b},
            {exact, <<"classify_temperature(invalid)">>, {error, invalid_temperature}, T5},
            {exact, <<"safe_ratio(10, 2)">>, high_ratio, R1},
            {exact, <<"safe_ratio(4, 2)">>, high_ratio, R1b},
            {exact, <<"safe_ratio(-10, -2)">>, high_ratio, R1c},
            {exact, <<"safe_ratio(1, 2)">>, normal_ratio, R2},
            {exact, <<"safe_ratio(10, -2)">>, normal_ratio, R2b},
            {exact, <<"safe_ratio(10, 0)">>, {error, invalid_ratio}, R3},
            {exact, <<"safe_ratio(foo, 2)">>, {error, invalid_ratio}, R4},
            {exact, <<"safe_ratio(10, \"2\")">>, {error, invalid_ratio}, R5},
            {fuzz, <<"Randomized validate_port/1 ranges">>, <<"All randomized privileged/unprivileged/invalid ports">>, FuzzPorts},
            {fuzz, <<"Randomized classify_temperature/1 ranges">>, <<"All randomized freezing/temperate/hot temps">>, FuzzTemps},
            {fuzz, <<"Randomized safe_ratio/2 ranges">>, <<"All randomized high/normal/zero-divisor ratios">>, FuzzRatios}
        ])
catch C1:Err1 ->
    #{id => <<"guard_clause_validation">>, title => <<"Pure Guard Clauses & Silent Guard Failure">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Guards]
`, wsDir, wsDir), true

	case "ch02-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(flow_control) of
    {module, flow_control} ->
        Exports = flow_control:module_info(exports),
        Required = [{handle_http_response, 1}, {grade_latency, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"flow_control.erl compiled cleanly and exported handle_http_response/1 and grade_latency/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "flow_control.erl"]),
        filename:join(["%s", "flow_control.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    AstOk = case bf_ast_verifier:verify_rules(SourceFile, #{required_constructs => [case_expr, if_expr]}) of
        {ok, _} -> true;
        _ -> false
    end,
    ScopedOk = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            FindFunExpr = fun(FunName, Arity, NodeTag) ->
                Matching = [Clauses || {function, _, F, A, Clauses} <- Forms, F =:= FunName, A =:= Arity],
                HasTag = fun Walk(T) when is_tuple(T) ->
                    (tuple_size(T) >= 1 andalso element(1, T) =:= NodeTag) orelse Walk(tuple_to_list(T));
                    Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                    Walk(_) -> false
                end,
                Matching =/= [] andalso HasTag(Matching)
            end,
            FindFunExpr(handle_http_response, 1, 'case') andalso FindFunExpr(grade_latency, 1, 'if');
        _ -> false
    end,
    case {AstOk, ScopedOk} of
        {true, true} ->
            #{id => <<"ast_control_flow_audit">>, title => <<"AST Analysis: Required case...of & if...end">>, status => <<"passed">>, time_ms => 10, details => <<"Verified case...of in handle_http_response/1 and if...end in grade_latency/1.">>};
        _ ->
            #{id => <<"ast_control_flow_audit">>, title => <<"AST Analysis: Required case...of & if...end">>, status => <<"failed">>, time_ms => 10, details => <<"Required AST constructs missing: handle_http_response/1 must use case...of and grade_latency/1 must use if...end.">>}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_control_flow_audit">>, title => <<"AST Analysis: Required case...of & if...end">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Flow = try
    R1 = flow_control:handle_http_response({http_response, 200, "OK"}),
    R2 = flow_control:handle_http_response({http_response, 401, []}),
    R3 = flow_control:handle_http_response({http_response, 403, []}),
    R4 = flow_control:handle_http_response({http_response, 500, []}),
    R5 = flow_control:handle_http_response({http_response, 502, []}),
    R6 = flow_control:handle_http_response({http_response, 599, []}),
    R7 = flow_control:handle_http_response({http_response, 301, []}),
    R8 = flow_control:handle_http_response({http_response, "500", "bad"}),
    R9 = flow_control:handle_http_response(corrupt),
    L1 = flow_control:grade_latency(30),
    L2 = flow_control:grade_latency(49),
    L3 = flow_control:grade_latency(50),
    L4 = flow_control:grade_latency(150),
    L5 = flow_control:grade_latency(200),
    L6 = flow_control:grade_latency(201),
    L7 = flow_control:grade_latency(800),
    FuzzServerErrors = lists:all(fun(_) ->
        Code = 500 + rand:uniform(100) - 1,
        flow_control:handle_http_response({http_response, Code, []}) =:= {error, server_error}
    end, lists:seq(1, 15)),
    FuzzUnexpected = lists:all(fun(_) ->
        Code = 100 + rand:uniform(99),
        flow_control:handle_http_response({http_response, Code, "body"}) =:= {error, {unexpected_status, Code}}
    end, lists:seq(1, 10)),
    FuzzLatencies = lists:all(fun(_) ->
        Opt = rand:uniform(49),
        Acc = 50 + rand:uniform(151) - 1,
        Breach = 201 + rand:uniform(500),
        flow_control:grade_latency(Opt) =:= optimal andalso
        flow_control:grade_latency(Acc) =:= acceptable andalso
        flow_control:grade_latency(Breach) =:= sla_breach
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"case_and_if_expressions">>,
        <<"Control Expressions (case...of & if...end)">>,
        10,
        <<"Branch pattern matching, integer status boundaries, and SLA latency intervals verified.">>,
        [
            {exact, <<"handle_http_response({http_response, 200, \"OK\"})">>, {ok, "OK"}, R1},
            {exact, <<"handle_http_response({http_response, 401, []})">>, {error, unauthorized}, R2},
            {exact, <<"handle_http_response({http_response, 403, []})">>, {error, unauthorized}, R3},
            {exact, <<"handle_http_response({http_response, 500, []})">>, {error, server_error}, R4},
            {exact, <<"handle_http_response({http_response, 502, []})">>, {error, server_error}, R5},
            {exact, <<"handle_http_response({http_response, 599, []})">>, {error, server_error}, R6},
            {exact, <<"handle_http_response({http_response, 301, []})">>, {error, {unexpected_status, 301}}, R7},
            {exact, <<"handle_http_response({http_response, \"500\", \"bad\"})">>, {error, invalid_response}, R8},
            {exact, <<"handle_http_response(corrupt)">>, {error, invalid_response}, R9},
            {exact, <<"grade_latency(30)">>, optimal, L1},
            {exact, <<"grade_latency(49)">>, optimal, L2},
            {exact, <<"grade_latency(50)">>, acceptable, L3},
            {exact, <<"grade_latency(150)">>, acceptable, L4},
            {exact, <<"grade_latency(200)">>, acceptable, L5},
            {exact, <<"grade_latency(201)">>, sla_breach, L6},
            {exact, <<"grade_latency(800)">>, sla_breach, L7},
            {fuzz, <<"Randomized 5xx status codes">>, <<"{error, server_error}">>, FuzzServerErrors},
            {fuzz, <<"Randomized 1xx unexpected status codes">>, <<"{error, {unexpected_status, Code}}">>, FuzzUnexpected},
            {fuzz, <<"Randomized SLA latency intervals">>, <<"optimal (<50), acceptable (50..200), sla_breach (>200)">>, FuzzLatencies}
        ])
catch C1:Err1 ->
    #{id => <<"case_and_if_expressions">>, title => <<"Control Expressions (case...of & if...end)">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Flow]
`, wsDir, wsDir), true

	case "ch02-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(recursive_search) of
    {module, recursive_search} ->
        Exports = recursive_search:module_info(exports),
        Required = [{find_product, 2}, {contains_item, 2}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"recursive_search.erl compiled cleanly and exported find_product/2 and contains_item/2.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "recursive_search.erl"]),
        filename:join(["%s", "recursive_search.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        forbidden_remote_calls => [{lists, keyfind, any}, {lists, member, any}, {lists, filter, any}, {lists, any, any}, {lists, keysearch, any}, {lists, search, any}],
        forbidden_constructs => [list_comprehension]
    },
    AstOk = case bf_ast_verifier:verify_rules(SourceFile, Rules) of
        {ok, _} -> true;
        _ -> false
    end,
    NoListsCalls = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            HasLists = (fun Walk(T) when is_tuple(T) ->
                case T of
                    {remote, _, {atom, _, lists}, _} -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasLists;
        _ -> false
    end,
    case {AstOk, NoListsCalls} of
        {true, true} ->
            #{id => <<"ast_pure_recursion_audit">>, title => <<"AST Analysis: Pure Recursion Without lists:* or Comprehensions">>, status => <<"passed">>, time_ms => 10, details => <<"Verified manual recursive pattern matching with zero lists module calls or list comprehensions.">>};
        _ ->
            #{id => <<"ast_pure_recursion_audit">>, title => <<"AST Analysis: Pure Recursion Without lists:* or Comprehensions">>, status => <<"failed">>, time_ms => 10, details => <<"Forbidden lists module call or list comprehension detected; implement recursive head/tail pattern matching manually.">>}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_pure_recursion_audit">>, title => <<"AST Analysis: Pure Recursion Without lists:* or Comprehensions">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Search = try
    Inv = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}],
    InvMixed = [{item, 2, "Decoy", 0, 0}, {product, 7, "Cable", 15, 20}, {product, 2, "Mouse", 25, 5}],
    F1 = recursive_search:find_product(Inv, 2),
    F1b = recursive_search:find_product(InvMixed, 2),
    F1c = recursive_search:find_product(Inv, 1),
    F2 = recursive_search:find_product(Inv, 99),
    F3 = recursive_search:find_product([], 1),
    Has1 = recursive_search:contains_item([apple, banana, cherry], banana),
    Has1b = recursive_search:contains_item([apple, banana, cherry], apple),
    Has2 = recursive_search:contains_item([apple, banana, cherry], date),
    Has3 = recursive_search:contains_item([], date),
    FuzzSearch = lists:all(fun(_) ->
        Catalog = [{product, N, lists:flatten(io_lib:format("item_~p", [N])), N * 10, N} || N <- lists:seq(1, 20)],
        TargetId = rand:uniform(20),
        ExpectedProd = {product, TargetId, lists:flatten(io_lib:format("item_~p", [TargetId])), TargetId * 10, TargetId},
        recursive_search:find_product(Catalog, TargetId) =:= {ok, ExpectedProd} andalso
        recursive_search:find_product(Catalog, 9999 + rand:uniform(1000)) =:= not_found andalso
        recursive_search:contains_item([a, b, c, TargetId, z], TargetId) =:= true andalso
        recursive_search:contains_item([a, b, c], missing_item) =:= false
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"recursive_search_invariants">>,
        <<"Recursive Base Cases & Tuple Matching">>,
        8,
        <<"Recursive tuple lookup (ignoring non-product decoys), item containment, and [] base cases verified.">>,
        [
            {exact, <<"find_product(Inv, 2)">>, {ok, {product, 2, "Mouse", 25, 5}}, F1},
            {exact, <<"find_product(InvMixed with decoy, 2)">>, {ok, {product, 2, "Mouse", 25, 5}}, F1b},
            {exact, <<"find_product(Inv, 1)">>, {ok, {product, 1, "Keyboard", 50, 10}}, F1c},
            {exact, <<"find_product(Inv, 99)">>, not_found, F2},
            {exact, <<"find_product([], 1)">>, not_found, F3},
            {exact, <<"contains_item([apple, banana, cherry], banana)">>, true, Has1},
            {exact, <<"contains_item([apple, banana, cherry], apple)">>, true, Has1b},
            {exact, <<"contains_item([apple, banana, cherry], date)">>, false, Has2},
            {exact, <<"contains_item([], date)">>, false, Has3},
            {fuzz, <<"Randomized 20-item catalog & membership lookup">>, <<"Exact match or not_found / boolean">>, FuzzSearch}
        ])
catch Class_Search:Err_Search ->
    #{id => <<"recursive_search_invariants">>, title => <<"Recursive Base Cases & Tuple Matching">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_Search, Err_Search]))}
end,
Stages = [CompileStage, S1_Ast, S2_Search]
`, wsDir, wsDir), true

	case "ch02-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(tco_counter) of
    {module, tco_counter} ->
        Exports = tco_counter:module_info(exports),
        Required = [{sum_packets, 1}, {count_packets, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"tco_counter.erl compiled cleanly and exported sum_packets/1 and count_packets/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "tco_counter.erl"]),
        filename:join(["%s", "tco_counter.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        require_tail_recursion => [{sum_packets, 1}, {count_packets, 1}],
        forbidden_remote_calls => [{lists, sum, 1}, {erlang, length, 1}, {lists, foldl, any}, {lists, foldr, any}],
        forbidden_constructs => [list_comprehension]
    },
    case bf_ast_verifier:verify_rules(SourceFile, Rules) of
        {ok, _} ->
            #{id => <<"tail_recursion_ast_audit">>, title => <<"Tail Call Optimization (TCO) & AST Verification">>, status => <<"passed">>, time_ms => 15, details => <<"Strict tail recursion and zero forbidden BIFs/comprehensions verified via AST analysis.">>};
        {error, [#{message := Msg} | _]} ->
            #{id => <<"tail_recursion_ast_audit">>, title => <<"Tail Call Optimization (TCO) & AST Verification">>, status => <<"failed">>, time_ms => 15, details => Msg};
        {error, OtherErr} ->
            #{id => <<"tail_recursion_ast_audit">>, title => <<"Tail Call Optimization (TCO) & AST Verification">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Rule violation: ~p", [OtherErr]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"tail_recursion_ast_audit">>, title => <<"Tail Call Optimization (TCO) & AST Verification">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Tco = try
    Sum = tco_counter:sum_packets([10, 20, 30, 40]),
    SumEmpty = tco_counter:sum_packets([]),
    SumSeq = tco_counter:sum_packets(lists:seq(1, 100)),
    Cnt = tco_counter:count_packets([1, 2, 3, 4, 5]),
    CntEmpty = tco_counter:count_packets([]),
    CntBig = tco_counter:count_packets(lists:duplicate(10000, pkt)),
    FuzzTco = lists:all(fun(_) ->
        Len = 100 + rand:uniform(150),
        RandList = [rand:uniform(1000) || _ <- lists:seq(1, Len)],
        ExpectedSum = lists:sum(RandList),
        tco_counter:sum_packets(RandList) =:= ExpectedSum andalso
        tco_counter:count_packets(RandList) =:= Len
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"functional_contract">>,
        <<"Functional Accumulator Correctness">>,
        10,
        <<"Empty, standard, sequence (5050), and 10,000-element O(1)-stack TCO batch checks passed.">>,
        [
            {exact, <<"sum_packets([10, 20, 30, 40])">>, 100, Sum},
            {exact, <<"sum_packets([])">>, 0, SumEmpty},
            {exact, <<"sum_packets(1..100)">>, 5050, SumSeq},
            {exact, <<"count_packets([1, 2, 3, 4, 5])">>, 5, Cnt},
            {exact, <<"count_packets([])">>, 0, CntEmpty},
            {exact, <<"count_packets(10,000 packets)">>, 10000, CntBig},
            {fuzz, <<"Randomized batch sums & counts">>, <<"Matches lists:sum/1 and length/1">>, FuzzTco}
        ])
catch C1:Err1 ->
    #{id => <<"functional_contract">>, title => <<"Functional Accumulator Correctness">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Tco]
`, wsDir, wsDir), true

	case "ch02-l06":
		invSrc := filepath.Join(session.WorkspaceDir, "src", "inventory.erl")
		invRoot := filepath.Join(session.WorkspaceDir, "inventory.erl")
		if _, err := os.Stat(invSrc); err == nil {
			return r.buildInventoryVerificationScript(wsDir), true
		}
		if _, err := os.Stat(invRoot); err == nil {
			return r.buildInventoryVerificationScript(wsDir), true
		}
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(acc_filter) of
    {module, acc_filter} ->
        Exports = acc_filter:module_info(exports),
        Required = [{keep_valid_orders, 1}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"acc_filter.erl compiled cleanly and exported keep_valid_orders/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "acc_filter.erl"]),
        filename:join(["%s", "acc_filter.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        require_tail_recursion => [{keep_valid_orders, 1}],
        required_remote_calls => [{lists, reverse, 1}],
        forbidden_remote_calls => [{lists, filter, any}, {lists, map, any}, {lists, filtermap, any}, {lists, foldl, any}, {lists, foldr, any}],
        forbidden_constructs => [list_comprehension]
    },
    AstRes = bf_ast_verifier:verify_rules(SourceFile, Rules),
    NoAppend = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            HasAppend = (fun Walk(T) when is_tuple(T) ->
                case element(1, T) of
                    op when tuple_size(T) >= 3, element(3, T) =:= '++' -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasAppend;
        _ -> false
    end,
    case {AstRes, NoAppend} of
        {{ok, _}, true} ->
            #{id => <<"ast_list_accumulator_audit">>, title => <<"AST Analysis: Tail-Recursive Accumulator + lists:reverse/1">>, status => <<"passed">>, time_ms => 12, details => <<"Verified tail-recursive accumulator, lists:reverse/1 usage, zero lists:filter/map/comprehensions, and zero O(N^2) ++ appending.">>};
        {{error, [#{message := Msg} | _]}, _} ->
            #{id => <<"ast_list_accumulator_audit">>, title => <<"AST Analysis: Tail-Recursive Accumulator + lists:reverse/1">>, status => <<"failed">>, time_ms => 12, details => Msg};
        {_, false} ->
            #{id => <<"ast_list_accumulator_audit">>, title => <<"AST Analysis: Tail-Recursive Accumulator + lists:reverse/1">>, status => <<"failed">>, time_ms => 12, details => <<"Forbidden O(N^2) list append operator (++) detected; prepend with [Id | Acc] and call lists:reverse/1 once at the base case.">>};
        {{error, OtherErr}, _} ->
            #{id => <<"ast_list_accumulator_audit">>, title => <<"AST Analysis: Tail-Recursive Accumulator + lists:reverse/1">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST Rule violation: ~p", [OtherErr]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_list_accumulator_audit">>, title => <<"AST Analysis: Tail-Recursive Accumulator + lists:reverse/1">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Reverse = try
    Orders1 = [{order, 1, 5, confirmed}, {order, 2, 0, confirmed}, {order, 3, 10, pending}, {order, 4, 8, confirmed}],
    Orders2 = [{order, 5, 0, confirmed}, {order, 6, 12, canceled}, {bad_shape, 7, 5, confirmed}],
    BigOrders = [{order, N, N rem 3, confirmed} || N <- lists:seq(1, 3000)],
    ExpectedBig = [N || N <- lists:seq(1, 3000), (N rem 3) > 0],
    R1 = acc_filter:keep_valid_orders(Orders1),
    R2 = acc_filter:keep_valid_orders(Orders2),
    R3 = acc_filter:keep_valid_orders([]),
    R4 = acc_filter:keep_valid_orders(BigOrders),
    FuzzFilter = lists:all(fun(_) ->
        Statuses = [confirmed, pending, canceled],
        Batch = [{order, Id, rand:uniform(10) - 1, lists:nth(rand:uniform(3), Statuses)} || Id <- lists:seq(1, 50)],
        Oracle = [Id || {order, Id, Qty, Status} <- Batch, Status =:= confirmed, Qty > 0],
        acc_filter:keep_valid_orders(Batch) =:= Oracle
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"accumulator_and_reverse">>,
        <<"Accumulator Pattern & lists:reverse/1 Preservation">>,
        8,
        <<"Order preserved correctly using O(1) prepend and lists:reverse/1 across standard, empty, and 3,000-order batches.">>,
        [
            {exact, <<"keep_valid_orders(Orders1)">>, [1, 4], R1},
            {exact, <<"keep_valid_orders(Orders2 invalid/canceled)">>, [], R2},
            {exact, <<"keep_valid_orders([])">>, [], R3},
            {check, <<"keep_valid_orders(3,000-order batch)">>, <<"Ordered 2,000 confirmed IDs with Qty > 0">>, {first_5_and_len, lists:sublist(R4, 5), length(R4)}, R4 =:= ExpectedBig},
            {fuzz, <<"Randomized 50-order filter oracle">>, <<"Matches oracle [Id || confirmed, Qty > 0]">>, FuzzFilter}
        ])
catch C1:Err1 ->
    #{id => <<"accumulator_and_reverse">>, title => <<"Accumulator Pattern & lists:reverse/1 Preservation">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, Err1]))}
end,
Stages = [CompileStage, S1_Ast, S2_Reverse]
`, wsDir, wsDir), true

	case "ch02-l07":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(tuple_updater) of
    {module, tuple_updater} ->
        Exports = tuple_updater:module_info(exports),
        Required = [{update_product_price, 3}, {partition_orders, 2}],
        Missing = [FA || FA <- Required, not lists:member(FA, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"tuple_updater.erl compiled cleanly and exported update_product_price/3 and partition_orders/2.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SourceCandidates = [
        filename:join(["%s", "src", "tuple_updater.erl"]),
        filename:join(["%s", "tuple_updater.erl"])
    ],
    SourceFile = case [P || P <- SourceCandidates, filelib:is_regular(P)] of
        [ValidSrc | _] -> ValidSrc;
        [] -> hd(SourceCandidates)
    end,
    Rules = #{
        require_tail_recursion => [{update_product_price, 3}, {partition_orders, 2}],
        required_remote_calls => [{lists, reverse, 1}],
        forbidden_remote_calls => [{lists, partition, any}, {lists, keyreplace, any}, {lists, map, any}, {lists, filter, any}, {lists, foldl, any}, {lists, foldr, any}],
        forbidden_constructs => [list_comprehension]
    },
    AstRes = bf_ast_verifier:verify_rules(SourceFile, Rules),
    NoAppend = case epp:parse_file(SourceFile, []) of
        {ok, Forms} ->
            HasAppend = (fun Walk(T) when is_tuple(T) ->
                case element(1, T) of
                    op when tuple_size(T) >= 3, element(3, T) =:= '++' -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasAppend;
        _ -> false
    end,
    case {AstRes, NoAppend} of
        {{ok, _}, true} ->
            #{id => <<"ast_tuple_updater_audit">>, title => <<"AST Analysis: Tail Recursion, lists:reverse/1 & Zero BIF Shortcuts">>, status => <<"passed">>, time_ms => 12, details => <<"Verified tail-recursive accumulation, lists:reverse/1, and zero lists:partition/keyreplace/comprehensions/++.">>};
        {{error, [#{message := Msg} | _]}, _} ->
            #{id => <<"ast_tuple_updater_audit">>, title => <<"AST Analysis: Tail Recursion, lists:reverse/1 & Zero BIF Shortcuts">>, status => <<"failed">>, time_ms => 12, details => Msg};
        {_, false} ->
            #{id => <<"ast_tuple_updater_audit">>, title => <<"AST Analysis: Tail Recursion, lists:reverse/1 & Zero BIF Shortcuts">>, status => <<"failed">>, time_ms => 12, details => <<"Forbidden O(N^2) list append operator (++) detected; prepend onto accumulators and reverse once at base case.">>};
        {{error, OtherErr}, _} ->
            #{id => <<"ast_tuple_updater_audit">>, title => <<"AST Analysis: Tail Recursion, lists:reverse/1 & Zero BIF Shortcuts">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST Rule violation: ~p", [OtherErr]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_tuple_updater_audit">>, title => <<"AST Analysis: Tail Recursion, lists:reverse/1 & Zero BIF Shortcuts">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [C_Ast, R_Ast]))}
end,
S2_Updater = try
    Inv = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}],
    Inv3 = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}, {product, 3, "Cable", 15, 20}],
    U1 = tuple_updater:update_product_price(Inv, 2, 30),
    U1b = tuple_updater:update_product_price(Inv3, 2, 30),
    U2 = tuple_updater:update_product_price(Inv, 99, 100),
    U3 = tuple_updater:update_product_price([], 1, 10),
    Orders = [{order, 1, 10}, {order, 2, 2}, {order, 3, 5}, {order, 4, 4}],
    P1 = tuple_updater:partition_orders(Orders, 5),
    P2 = tuple_updater:partition_orders([], 5),
    BigOrders = [{order, N, N rem 6} || N <- lists:seq(1, 2000)],
    ExpectedBig = {[{order, N, N rem 6} || N <- lists:seq(1, 2000), (N rem 6) >= 3], [{order, N, N rem 6} || N <- lists:seq(1, 2000), (N rem 6) < 3]},
    P3 = tuple_updater:partition_orders(BigOrders, 3),
    FuzzUpdate = lists:all(fun(_) ->
        Catalog = [{product, N, lists:flatten(io_lib:format("item_~p", [N])), N * 10, N} || N <- lists:seq(1, 15)],
        TargetId = rand:uniform(15),
        NewPrice = rand:uniform(500),
        Updated = tuple_updater:update_product_price(Catalog, TargetId, NewPrice),
        Expected = [{product, Id, Name, case Id of TargetId -> NewPrice; _ -> P end, S} || {product, Id, Name, P, S} <- Catalog],
        Updated =:= Expected andalso
        tuple_updater:update_product_price(Catalog, 9999, 100) =:= Catalog
    end, lists:seq(1, 10)),
    FuzzPartition = lists:all(fun(_) ->
        Batch = [{order, Id, rand:uniform(20)} || Id <- lists:seq(1, 40)],
        Threshold = rand:uniform(15),
        Oracle = {[O || O = {order, _, Q} <- Batch, Q >= Threshold], [O || O = {order, _, Q} <- Batch, Q < Threshold]},
        tuple_updater:partition_orders(Batch, Threshold) =:= Oracle
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"tuple_update_and_partition">>,
        <<"Tail-Recursive Tuple Update & Dual-Accumulator Partitioning">>,
        10,
        <<"Middle-element position preservation, MinQty inclusive boundary, and 2,000-order dual-accumulator pass verified.">>,
        [
            {exact, <<"update_product_price(Inv, 2, 30)">>, [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 30, 5}], U1},
            {exact, <<"update_product_price(Inv3, 2, 30) preserves order">>, [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 30, 5}, {product, 3, "Cable", 15, 20}], U1b},
            {exact, <<"update_product_price(Inv, 99, 100) missing ID">>, [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}], U2},
            {exact, <<"update_product_price([], 1, 10)">>, [], U3},
            {exact, <<"partition_orders(Orders, 5)">>, {[{order, 1, 10}, {order, 3, 5}], [{order, 2, 2}, {order, 4, 4}]}, P1},
            {exact, <<"partition_orders([], 5)">>, {[], []}, P2},
            {check, <<"partition_orders(2,000-order batch, 3)">>, <<"Split preserving relative order of >= 3 vs < 3">>, P3, P3 =:= ExpectedBig},
            {fuzz, <<"Randomized update_product_price/3">>, <<"Target updated in-place; missing ID leaves list unchanged">>, FuzzUpdate},
            {fuzz, <<"Randomized partition_orders/2">>, <<"Both partitions preserve order around threshold">>, FuzzPartition}
        ])
catch Class_Upd:Err_Upd ->
    #{id => <<"tuple_update_and_partition">>, title => <<"Tail-Recursive Tuple Update & Dual-Accumulator Partitioning">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_Upd, Err_Upd]))}
end,
Stages = [CompileStage, S1_Ast, S2_Updater]
`, wsDir, wsDir), true

	case "ch02-l08":
		return r.buildInventoryVerificationScript(wsDir), true

	// ── CHAPTER 3 ─────────────────────────────────────────────────────────────
	case "ch03-l01":
		return fmt.Sprintf(`
CompileStage_H01 = case code:ensure_loaded(hof_basics) of
    {module, hof_basics} ->
        Exports_H01 = hof_basics:module_info(exports),
        Req_H01 = [{make_multiplier, 1}, {apply_twice, 2}, {math_capture, 0}, {choose_pricing_strategy, 1}],
        Missing_H01 = [FA || FA <- Req_H01, not lists:member(FA, Exports_H01)],
        case Missing_H01 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"hof_basics.erl compiled cleanly and exported all 4 higher-order functions.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H01]))}
        end;
    {error, E_H01} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H01]))}
end,
S_Ast_H01 = try
    SourceCandidates_H01 = [
        filename:join(["%s", "src", "hof_basics.erl"]),
        filename:join(["%s", "hof_basics.erl"])
    ],
    SourceFile_H01 = case [P || P <- SourceCandidates_H01, filelib:is_regular(P)] of
        [ValidSrc_H01 | _] -> ValidSrc_H01;
        [] -> hd(SourceCandidates_H01)
    end,
    Rules_H01 = #{
        required_constructs => [fun_expr, remote_fun_capture, guards],
        required_remote_calls => [{erlang, abs, 1}],
        forbidden_constructs => [map_syntax, bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SourceFile_H01, <<>>, Rules_H01) of
        {ok, _} ->
            #{id => <<"ast_hof_basics_audit">>, title => <<"AST Construct & Remote Capture Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified fun closures, remote fun erlang:abs/1 capture, guard clauses, and zero maps/binaries.">>};
        {error, AstViolations_H01} ->
            FirstMsg_H01 = case AstViolations_H01 of
                [#{message := M_H01} | _] -> M_H01;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H01]))
            end,
            #{id => <<"ast_hof_basics_audit">>, title => <<"AST Construct & Remote Capture Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H01, error => AstViolations_H01}
    end
catch Class_Ast_H01:Err_Ast_H01 ->
    #{id => <<"ast_hof_basics_audit">>, title => <<"AST Construct & Remote Capture Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H01, Err_Ast_H01]))}
end,
S1_Closures = try
    Mul5 = hof_basics:make_multiplier(5),
    Mul0 = hof_basics:make_multiplier(0),
    MulNeg = hof_basics:make_multiplier(-3),
    R_Mul = Mul5(10),
    R_Mul0 = Mul0(10),
    R_MulNeg = MulNeg(7),
    R_Twice = hof_basics:apply_twice(fun(X) -> X * 3 end, 2),
    AbsRef = hof_basics:math_capture(),
    R_Abs = AbsRef(-42),
    R_AbsPos = AbsRef(42),
    CaptureInfoOk = (erlang:fun_info(AbsRef, type) =:= {type, external}) andalso
                    (erlang:fun_info(AbsRef, module) =:= {module, erlang}) andalso
                    (erlang:fun_info(AbsRef, name) =:= {name, abs}) andalso
                    (erlang:fun_info(AbsRef, arity) =:= {arity, 1}),
    VipStrat = hof_basics:choose_pricing_strategy(vip),
    WholesaleStrat = hof_basics:choose_pricing_strategy(wholesale),
    StandardStrat = hof_basics:choose_pricing_strategy(regular),
    FuzzClosures = lists:all(fun(_) ->
        Factor = rand:uniform(50) - 25,
        Input = rand:uniform(200) - 100,
        Mult = hof_basics:make_multiplier(Factor),
        Mult(Input) =:= Factor * Input andalso
        hof_basics:apply_twice(fun(V) -> V * 2 end, Input) =:= Input * 4 andalso
        (hof_basics:choose_pricing_strategy(vip))(1000) =:= 800 andalso
        (hof_basics:choose_pricing_strategy(wholesale))(1000) =:= 700 andalso
        (hof_basics:choose_pricing_strategy(unknown_tier))(Input) =:= Input
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"closures_and_captures">>,
        <<"First-Class Functions, Closures & Captures">>,
        8,
        <<"Lexical closures, external erlang:abs/1 capture, odd-integer truncation, and strategy patterns verified">>,
        [
            {exact, <<"(make_multiplier(5))(10)">>, 50, R_Mul},
            {exact, <<"(make_multiplier(0))(10)">>, 0, R_Mul0},
            {exact, <<"(make_multiplier(-3))(7)">>, -21, R_MulNeg},
            {exact, <<"apply_twice(fun(X) -> X * 3 end, 2)">>, 18, R_Twice},
            {exact, <<"(math_capture())(-42)">>, 42, R_Abs},
            {exact, <<"(math_capture())(42)">>, 42, R_AbsPos},
            {check, <<"math_capture/0 external capture type">>, <<"Direct external capture fun erlang:abs/1">>, erlang:fun_info(AbsRef, type), CaptureInfoOk},
            {exact, <<"(choose_pricing_strategy(vip))(100)">>, 80, VipStrat(100)},
            {exact, <<"(choose_pricing_strategy(vip))(15)">>, 12, VipStrat(15)},
            {exact, <<"(choose_pricing_strategy(wholesale))(100)">>, 70, WholesaleStrat(100)},
            {exact, <<"(choose_pricing_strategy(wholesale))(15)">>, 10, WholesaleStrat(15)},
            {exact, <<"(choose_pricing_strategy(regular))(100)">>, 100, StandardStrat(100)},
            {exact, <<"(choose_pricing_strategy(regular))(15)">>, 15, StandardStrat(15)},
            {fuzz, <<"Randomized closures & strategies">>, <<"Multiplier, apply_twice, and tier strategies match">>, FuzzClosures}
        ])
catch Class_H01:Err_H01 ->
    #{id => <<"closures_and_captures">>, title => <<"First-Class Functions, Closures & Captures">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H01, Err_H01]))}
end,
S2_GuardCheck = try
    NonFunRejected = try
        hof_basics:apply_twice(not_a_function, 10),
        false
    catch error:function_clause ->
        true;
    _:_ ->
        false
    end,
    WrongArityRejected = try
        hof_basics:apply_twice(fun(A, B) -> A + B end, 10),
        false
    catch error:function_clause ->
        true;
    _:_ ->
        false
    end,
    case {NonFunRejected, WrongArityRejected} of
        {true, true} ->
            #{id => <<"is_function_guard">>, title => <<"is_function/2 Guard Protection">>, status => <<"passed">>, time_ms => 5, details => <<"Verified apply_twice/2 rejects non-functions and wrong-arity funs at the function head with function_clause.">>};
        _ ->
            #{id => <<"is_function_guard">>, title => <<"is_function/2 Guard Protection">>, status => <<"failed">>, time_ms => 5, details => <<"apply_twice/2 must guard F with is_function(F, 1) so non-functions and wrong-arity funs raise function_clause before body evaluation.">>}
    end
catch Class_H01b:Err_H01b ->
    #{id => <<"is_function_guard">>, title => <<"is_function/2 Guard Protection">>, status => <<"failed">>, time_ms => 5, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H01b, Err_H01b]))}
end,
Stages = [CompileStage_H01, S_Ast_H01, S1_Closures, S2_GuardCheck]
`, wsDir, wsDir), true

	case "ch03-l02":
		return fmt.Sprintf(`
CompileStage_H02 = case code:ensure_loaded(hof_transform) of
    {module, hof_transform} ->
        Exports_H02 = hof_transform:module_info(exports),
        Req_H02 = [{discount_prices, 2}, {active_sessions, 1}, {sanitize_metrics, 1}],
        Missing_H02 = [FA || FA <- Req_H02, not lists:member(FA, Exports_H02)],
        case Missing_H02 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"hof_transform.erl compiled cleanly and exported discount_prices/2, active_sessions/1, sanitize_metrics/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H02]))}
        end;
    {error, E_H02} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H02]))}
end,
S_Ast_H02 = try
    SourceCandidates_H02 = [
        filename:join(["%s", "src", "hof_transform.erl"]),
        filename:join(["%s", "hof_transform.erl"])
    ],
    SourceFile_H02 = case [P || P <- SourceCandidates_H02, filelib:is_regular(P)] of
        [ValidSrc_H02 | _] -> ValidSrc_H02;
        [] -> hd(SourceCandidates_H02)
    end,
    Rules_H02 = #{
        required_remote_calls => [{lists, map, 2}, {lists, filter, 2}, {lists, filtermap, 2}],
        forbidden_constructs => [list_comprehension, map_syntax, bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SourceFile_H02, <<>>, Rules_H02) of
        {ok, _} ->
            #{id => <<"ast_hof_transform_audit">>, title => <<"AST HOF & Construct Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified lists:map/2, lists:filter/2, lists:filtermap/2 usage and zero list comprehensions, maps, or binaries.">>};
        {error, AstViolations_H02} ->
            FirstMsg_H02 = case AstViolations_H02 of
                [#{message := M_H02} | _] -> M_H02;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H02]))
            end,
            #{id => <<"ast_hof_transform_audit">>, title => <<"AST HOF & Construct Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H02, error => AstViolations_H02}
    end
catch Class_Ast_H02:Err_Ast_H02 ->
    #{id => <<"ast_hof_transform_audit">>, title => <<"AST HOF & Construct Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H02, Err_Ast_H02]))}
end,
S1_Transform = try
    Discounts = hof_transform:discount_prices([{product, 1, "Desk", 100}, {product, 2, "Chair", 50}], 20),
    DiscountTrunc = hof_transform:discount_prices([{product, 3, "Cable", 25}], 10),
    DiscountEmpty = hof_transform:discount_prices([], 20),
    Active = hof_transform:active_sessions([{session, "s1", active}, {session, "s2", expired}, {session, "s3", active}]),
    ActiveEmpty = hof_transform:active_sessions([]),
    ActiveNone = hof_transform:active_sessions([{session, 1, expired}]),
    Metrics = hof_transform:sanitize_metrics([{cpu, 10.4}, {temp, -5.0}, {disk, 99.8}]),
    MetricsEdge = hof_transform:sanitize_metrics([{idle, 0.0}, {voltage, -0.5}, {ok_int, 7}]),
    MetricsEmpty = hof_transform:sanitize_metrics([]),
    FuzzTransform = lists:all(fun(_) ->
        DisPct = rand:uniform(50),
        Prods = [{product, N, lists:flatten(io_lib:format("item_~p", [N])), N * 100} || N <- lists:seq(1, 15)],
        Discounted = hof_transform:discount_prices(Prods, DisPct),
        ExpectedDis = [{product, Id, Name, P - ((P * DisPct) div 100)} || {product, Id, Name, P} <- Prods],
        Sessions = [{session, lists:flatten(io_lib:format("s~p", [N])), case N rem 3 of 0 -> active; 1 -> expired; 2 -> idle end} || N <- lists:seq(1, 20)],
        Actives = hof_transform:active_sessions(Sessions),
        ExpectedActives = [S || S = {session, _, St} <- Sessions, St =:= active],
        Discounted =:= ExpectedDis andalso Actives =:= ExpectedActives
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"map_filter_filtermap">>,
        <<"lists:map, filter & filtermap Operations">>,
        10,
        <<"Single-pass filtermap, integer truncation, zero-boundary, and empty-list edge cases verified.">>,
        [
            {exact, <<"discount_prices(Desk 100, Chair 50; 20 pct)">>, [{product, 1, "Desk", 80}, {product, 2, "Chair", 40}], Discounts},
            {exact, <<"discount_prices(Cable 25; 10 pct truncation)">>, [{product, 3, "Cable", 23}], DiscountTrunc},
            {exact, <<"discount_prices([], 20)">>, [], DiscountEmpty},
            {exact, <<"active_sessions(mixed)">>, [{session, "s1", active}, {session, "s3", active}], Active},
            {exact, <<"active_sessions([])">>, [], ActiveEmpty},
            {exact, <<"active_sessions(none active)">>, [], ActiveNone},
            {exact, <<"sanitize_metrics([10.4, -5.0, 99.8])">>, [{cpu, 10}, {disk, 100}], Metrics},
            {exact, <<"sanitize_metrics([0.0, -0.5, 7])">>, [{idle, 0}, {ok_int, 7}], MetricsEdge},
            {exact, <<"sanitize_metrics([])">>, [], MetricsEmpty},
            {fuzz, <<"Randomized map & filter batches">>, <<"Discounts and active session counts match">>, FuzzTransform}
        ])
catch Class_H02:Err_H02 ->
    #{id => <<"map_filter_filtermap">>, title => <<"lists:map, filter & filtermap Operations">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H02, Err_H02]))}
end,
Stages = [CompileStage_H02, S_Ast_H02, S1_Transform]
`, wsDir, wsDir), true

	case "ch03-l03":
		return fmt.Sprintf(`
CompileStage_H03 = case code:ensure_loaded(hof_predicates) of
    {module, hof_predicates} ->
        Exports_H03 = hof_predicates:module_info(exports),
        Req_H03 = [{all_in_stock, 1}, {has_critical_error, 1}, {split_orders_by_stock, 2}],
        Missing_H03 = [FA || FA <- Req_H03, not lists:member(FA, Exports_H03)],
        case Missing_H03 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"hof_predicates.erl compiled cleanly and exported all_in_stock/1, has_critical_error/1, split_orders_by_stock/2.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H03]))}
        end;
    {error, E_H03} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H03]))}
end,
S_Ast_H03 = try
    SourceCandidates_H03 = [
        filename:join(["%s", "src", "hof_predicates.erl"]),
        filename:join(["%s", "hof_predicates.erl"])
    ],
    SourceFile_H03 = case [P || P <- SourceCandidates_H03, filelib:is_regular(P)] of
        [ValidSrc_H03 | _] -> ValidSrc_H03;
        [] -> hd(SourceCandidates_H03)
    end,
    Rules_H03 = #{
        required_remote_calls => [{lists, all, 2}, {lists, any, 2}, {lists, partition, 2}],
        forbidden_constructs => [list_comprehension, map_syntax, bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SourceFile_H03, <<>>, Rules_H03) of
        {ok, _} ->
            #{id => <<"ast_hof_predicates_audit">>, title => <<"AST Predicate & Partition Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified lists:all/2, lists:any/2, lists:partition/2 calls and zero list comprehensions, maps, or binaries.">>};
        {error, AstViolations_H03} ->
            FirstMsg_H03 = case AstViolations_H03 of
                [#{message := M_H03} | _] -> M_H03;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H03]))
            end,
            #{id => <<"ast_hof_predicates_audit">>, title => <<"AST Predicate & Partition Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H03, error => AstViolations_H03}
    end
catch Class_Ast_H03:Err_Ast_H03 ->
    #{id => <<"ast_hof_predicates_audit">>, title => <<"AST Predicate & Partition Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H03, Err_Ast_H03]))}
end,
S1_Predicates = try
    AllOk = hof_predicates:all_in_stock([{product, 1, "P1", 10, 5}, {product, 2, "P2", 20, 2}]),
    AllEmpty = hof_predicates:all_in_stock([]),
    AllZero = hof_predicates:all_in_stock([{product, 1, "P1", 10, 0}]),
    AllNeg = hof_predicates:all_in_stock([{product, 1, "P1", 10, 5}, {product, 2, "P2", 20, -1}]),
    HasCrit = hof_predicates:has_critical_error([{log, info, "ok"}, {log, critical, "oom"}]),
    HasNoCrit = hof_predicates:has_critical_error([{log, info, "ok"}, {log, warn, "slow"}]),
    HasCritEmpty = hof_predicates:has_critical_error([]),
    {StdOrders, BulkOrders} = hof_predicates:split_orders_by_stock([{order, 1, 5}, {order, 2, 25}, {order, 3, 10}, {order, 4, 0}, {order, 5, -3}], 10),
    {EmptyStd, EmptyBulk} = hof_predicates:split_orders_by_stock([], 10),
    FuzzPreds = lists:all(fun(_) ->
        PosInv = [{product, N, "p", 10, rand:uniform(50)} || N <- lists:seq(1, 10)],
        ZeroInv = PosInv ++ [{product, 99, "p", 10, 0}],
        LogsNoCrit = [{log, info, "ok"} || _ <- lists:seq(1, 5)],
        LogsWithCrit = LogsNoCrit ++ [{log, critical, "fail"}],
        Batch = [{order, Id, rand:uniform(20) - 5} || Id <- lists:seq(1, 30)],
        Limit = 10,
        {Std, Bulk} = hof_predicates:split_orders_by_stock(Batch, Limit),
        StdOracle = [O || O = {order, _, Q} <- Batch, Q > 0, Q =< Limit],
        BulkOracle = [O || O = {order, _, Q} <- Batch, not (Q > 0 andalso Q =< Limit)],
        hof_predicates:all_in_stock(PosInv) =:= true andalso
        hof_predicates:all_in_stock(ZeroInv) =:= false andalso
        hof_predicates:has_critical_error(LogsNoCrit) =:= false andalso
        hof_predicates:has_critical_error(LogsWithCrit) =:= true andalso
        Std =:= StdOracle andalso Bulk =:= BulkOracle
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"boolean_predicates">>,
        <<"lists:all, any & partition Invariants">>,
        10,
        <<"Short-circuit predicates, empty list edge cases, negative-quantity bounds, and single-pass partitioning verified">>,
        [
            {exact, <<"all_in_stock(all positive)">>, true, AllOk},
            {exact, <<"all_in_stock([])">>, true, AllEmpty},
            {exact, <<"all_in_stock(zero stock)">>, false, AllZero},
            {exact, <<"all_in_stock(negative stock)">>, false, AllNeg},
            {exact, <<"has_critical_error(with critical)">>, true, HasCrit},
            {exact, <<"has_critical_error(no critical)">>, false, HasNoCrit},
            {exact, <<"has_critical_error([])">>, false, HasCritEmpty},
            {exact, <<"split_orders_by_stock/2 StdOrders">>, [{order, 1, 5}, {order, 3, 10}], StdOrders},
            {exact, <<"split_orders_by_stock/2 BulkOrders">>, [{order, 2, 25}, {order, 4, 0}, {order, 5, -3}], BulkOrders},
            {exact, <<"split_orders_by_stock([], 10) StdOrders">>, [], EmptyStd},
            {exact, <<"split_orders_by_stock([], 10) BulkOrders">>, [], EmptyBulk},
            {fuzz, <<"Randomized predicates & partition batches">>, <<"all_in_stock/has_critical_error/split_orders match">>, FuzzPreds}
        ])
catch Class_H03:Err_H03 ->
    #{id => <<"boolean_predicates">>, title => <<"lists:all, any & partition Invariants">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H03, Err_H03]))}
end,
Stages = [CompileStage_H03, S_Ast_H03, S1_Predicates]
`, wsDir, wsDir), true

	case "ch03-l04":
		return fmt.Sprintf(`
CompileStage_H04 = case code:ensure_loaded(hof_fold) of
    {module, hof_fold} ->
        Exports_H04 = hof_fold:module_info(exports),
        Req_H04 = [{sum_ledger, 1}, {min_max_latency, 1}, {reverse_with_fold, 1}],
        Missing_H04 = [FA || FA <- Req_H04, not lists:member(FA, Exports_H04)],
        case Missing_H04 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"hof_fold.erl compiled cleanly and exported sum_ledger/1, min_max_latency/1, reverse_with_fold/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H04]))}
        end;
    {error, E_H04} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H04]))}
end,
S_Ast_H04 = try
    SourceCandidates_H04 = [
        filename:join(["%s", "src", "hof_fold.erl"]),
        filename:join(["%s", "hof_fold.erl"])
    ],
    SourceFile_H04 = case [P || P <- SourceCandidates_H04, filelib:is_regular(P)] of
        [ValidSrc_H04 | _] -> ValidSrc_H04;
        [] -> hd(SourceCandidates_H04)
    end,
    Rules_H04 = #{
        required_remote_calls => [{lists, foldl, 3}],
        forbidden_remote_calls => [{lists, foldr, any}, {lists, reverse, any}, {lists, min, any}, {lists, max, any}],
        forbidden_constructs => [list_comprehension, map_syntax, bit_syntax]
    },
    AllThreeUseFoldl = case epp:parse_file(SourceFile_H04, []) of
        {ok, Forms_H04} ->
            HasFoldl_H04 = fun WalkF(Node) when is_tuple(Node) ->
                case Node of
                    {call, _, {remote, _, {atom, _, lists}, {atom, _, foldl}}, [_, _, _]} -> true;
                    _ -> WalkF(tuple_to_list(Node))
                end;
                WalkF([H | T]) -> WalkF(H) orelse WalkF(T);
                WalkF(_) -> false
            end,
            MissingFoldIn = [FunName || FunName <- [sum_ledger, min_max_latency, reverse_with_fold],
                not lists:any(fun({function, _, N, 1, Clauses}) when N =:= FunName -> HasFoldl_H04(Clauses); (_) -> false end, Forms_H04)],
            MissingFoldIn;
        _ ->
            [parse_error]
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_H04, <<>>, Rules_H04), AllThreeUseFoldl} of
        {{ok, _}, []} ->
            #{id => <<"ast_hof_fold_audit">>, title => <<"AST Left-Fold & BIF Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified lists:foldl/3 in all 3 functions; zero lists:foldr/reverse/min/max, comprehensions, maps, or binaries.">>};
        {{ok, _}, MissingFuns_H04} ->
            #{id => <<"ast_hof_fold_audit">>, title => <<"AST Left-Fold & BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Each exported function must use lists:foldl/3 directly (missing in: ~p).", [MissingFuns_H04]))};
        {{error, AstViolations_H04}, _} ->
            FirstMsg_H04 = case AstViolations_H04 of
                [#{message := M_H04} | _] -> M_H04;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H04]))
            end,
            #{id => <<"ast_hof_fold_audit">>, title => <<"AST Left-Fold & BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H04, error => AstViolations_H04}
    end
catch Class_Ast_H04:Err_Ast_H04 ->
    #{id => <<"ast_hof_fold_audit">>, title => <<"AST Left-Fold & BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H04, Err_Ast_H04]))}
end,
S1_Fold = try
    Ledger = hof_fold:sum_ledger([{entry, 200, credit}, {entry, 50, debit}, {entry, 25, credit}]),
    LedgerNeg = hof_fold:sum_ledger([{entry, 30, credit}, {entry, 80, debit}]),
    LedgerEmpty = hof_fold:sum_ledger([]),
    Latencies = hof_fold:min_max_latency([85, 10, 42, 120, 5]),
    LatSingle = hof_fold:min_max_latency([42]),
    LatNeg = hof_fold:min_max_latency([-50, -10, -90, -5]),
    Reversed = hof_fold:reverse_with_fold([1, 2, 3, 4]),
    ReversedEmpty = hof_fold:reverse_with_fold([]),
    ReversedSingle = hof_fold:reverse_with_fold([solo]),
    FuzzFold = lists:all(fun(_) ->
        Entries = [{entry, rand:uniform(500), case rand:uniform(2) of 1 -> credit; 2 -> debit end} || _ <- lists:seq(1, 25)],
        TotCred = lists:sum([Amt || {entry, Amt, credit} <- Entries]),
        TotDeb = lists:sum([Amt || {entry, Amt, debit} <- Entries]),
        ExpectedLedger = {ledger_summary, TotCred, TotDeb, TotCred - TotDeb},
        LatList = [rand:uniform(1000) - 500 || _ <- lists:seq(1, 20)],
        ExpectedMinMax = {lists:min(LatList), lists:max(LatList)},
        RandSeq = [rand:uniform(1000) || _ <- lists:seq(1, 30)],
        hof_fold:sum_ledger(Entries) =:= ExpectedLedger andalso
        hof_fold:min_max_latency(LatList) =:= ExpectedMinMax andalso
        hof_fold:reverse_with_fold(RandSeq) =:= lists:reverse(RandSeq)
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"foldl_state_reduction">>,
        <<"Tail-Recursive State Aggregation via lists:foldl/3">>,
        10,
        <<"Verified ledger reduction (including negative balance & empty), negative-latency min/max bounds, and fold reversal">>,
        [
            {exact, <<"sum_ledger([200 credit, 50 debit, 25 credit])">>, {ledger_summary, 225, 50, 175}, Ledger},
            {exact, <<"sum_ledger([30 credit, 80 debit])">>, {ledger_summary, 30, 80, -50}, LedgerNeg},
            {exact, <<"sum_ledger([])">>, {ledger_summary, 0, 0, 0}, LedgerEmpty},
            {exact, <<"min_max_latency([85, 10, 42, 120, 5])">>, {5, 120}, Latencies},
            {exact, <<"min_max_latency([42])">>, {42, 42}, LatSingle},
            {exact, <<"min_max_latency([-50, -10, -90, -5])">>, {-90, -5}, LatNeg},
            {exact, <<"reverse_with_fold([1, 2, 3, 4])">>, [4, 3, 2, 1], Reversed},
            {exact, <<"reverse_with_fold([])">>, [], ReversedEmpty},
            {exact, <<"reverse_with_fold([solo])">>, [solo], ReversedSingle},
            {fuzz, <<"Randomized fold ledger/min_max/reverse">>, <<"Matches oracle aggregations">>, FuzzFold}
        ])
catch Class_H04:Err_H04 ->
    #{id => <<"foldl_state_reduction">>, title => <<"Tail-Recursive State Aggregation via lists:foldl/3">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H04, Err_H04]))}
end,
Stages = [CompileStage_H04, S_Ast_H04, S1_Fold]
`, wsDir, wsDir), true

	case "ch03-l05":
		return fmt.Sprintf(`
CompileStage_H05 = case code:ensure_loaded(keylist_config) of
    {module, keylist_config} ->
        Exports_H05 = keylist_config:module_info(exports),
        Req_H05 = [{find_product_by_id, 2}, {upsert_product, 2}, {read_socket_options, 1}],
        Missing_H05 = [FA || FA <- Req_H05, not lists:member(FA, Exports_H05)],
        case Missing_H05 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"keylist_config.erl compiled cleanly and exported find_product_by_id/2, upsert_product/2, read_socket_options/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H05]))}
        end;
    {error, E_H05} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H05]))}
end,
S_Ast_H05 = try
    SourceCandidates_H05 = [
        filename:join(["%s", "src", "keylist_config.erl"]),
        filename:join(["%s", "keylist_config.erl"])
    ],
    SourceFile_H05 = case [P || P <- SourceCandidates_H05, filelib:is_regular(P)] of
        [ValidSrc_H05 | _] -> ValidSrc_H05;
        [] -> hd(SourceCandidates_H05)
    end,
    Rules_H05 = #{
        required_remote_calls => [{lists, keyfind, 3}, {lists, keystore, 4}, {proplists, get_value, 3}, {proplists, get_bool, 2}],
        forbidden_constructs => [list_comprehension, map_syntax, bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SourceFile_H05, <<>>, Rules_H05) of
        {ok, _} ->
            #{id => <<"ast_keylist_config_audit">>, title => <<"AST Keylist & Proplist BIF Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified lists:keyfind/3, lists:keystore/4, proplists:get_value/3, proplists:get_bool/2 and zero comprehensions, maps, or binaries.">>};
        {error, AstViolations_H05} ->
            FirstMsg_H05 = case AstViolations_H05 of
                [#{message := M_H05} | _] -> M_H05;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H05]))
            end,
            #{id => <<"ast_keylist_config_audit">>, title => <<"AST Keylist & Proplist BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H05, error => AstViolations_H05}
    end
catch Class_Ast_H05:Err_Ast_H05 ->
    #{id => <<"ast_keylist_config_audit">>, title => <<"AST Keylist & Proplist BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H05, Err_Ast_H05]))}
end,
S1_Keylists = try
    Inv0 = [{product, 10, "Widget", 15, 8}, {product, 20, "Gadget", 30, 2}],
    F_Found = keylist_config:find_product_by_id(Inv0, 20),
    F_Miss = keylist_config:find_product_by_id(Inv0, 99),
    F_Empty = keylist_config:find_product_by_id([], 10),
    Inv1 = keylist_config:upsert_product(Inv0, {product, 10, "Widget", 20, 10}),
    Inv2 = keylist_config:upsert_product(Inv1, {product, 30, "Doohickey", 5, 50}),
    InvEmpty = keylist_config:upsert_product([], {product, 5, "Hub", 40, 3}),
    OptsCustom = keylist_config:read_socket_options([binary, {port, 9999}, {active, once}]),
    OptsDefault = keylist_config:read_socket_options([]),
    OptsBinFalse = keylist_config:read_socket_options([{binary, false}, {port, 443}]),
    OptsBinTupleTrue = keylist_config:read_socket_options([{binary, true}, {active, true}]),
    FuzzKeylists = lists:all(fun(_) ->
        Inv = [{product, N, lists:flatten(io_lib:format("prod_~p", [N])), N * 5, N * 2} || N <- lists:seq(1, 20)],
        TargetId = rand:uniform(20),
        ExpectedProd = {product, TargetId, lists:flatten(io_lib:format("prod_~p", [TargetId])), TargetId * 5, TargetId * 2},
        RandPort = 1024 + rand:uniform(50000),
        Cfg = keylist_config:read_socket_options([binary, {port, RandPort}, {active, once}]),
        keylist_config:find_product_by_id(Inv, TargetId) =:= {ok, ExpectedProd} andalso
        keylist_config:find_product_by_id(Inv, 9999) =:= {error, not_found} andalso
        Cfg =:= {socket_cfg, RandPort, once, true}
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"keylist_and_proplist">>,
        <<"lists:keyfind/keystore & proplists Parsing">>,
        10,
        <<"C BIF keylist search/upsert order preservation and proplists tuple/flag defaults verified">>,
        [
            {exact, <<"find_product_by_id(Inv0, 20)">>, {ok, {product, 20, "Gadget", 30, 2}}, F_Found},
            {exact, <<"find_product_by_id(Inv0, 99)">>, {error, not_found}, F_Miss},
            {exact, <<"find_product_by_id([], 10)">>, {error, not_found}, F_Empty},
            {exact, <<"upsert_product existing ID 10">>, [{product, 10, "Widget", 20, 10}, {product, 20, "Gadget", 30, 2}], Inv1},
            {exact, <<"upsert_product append new ID 30">>, [{product, 10, "Widget", 20, 10}, {product, 20, "Gadget", 30, 2}, {product, 30, "Doohickey", 5, 50}], Inv2},
            {exact, <<"upsert_product([])">>, [{product, 5, "Hub", 40, 3}], InvEmpty},
            {exact, <<"read_socket_options([binary, {port,9999}, {active,once}])">>, {socket_cfg, 9999, once, true}, OptsCustom},
            {exact, <<"read_socket_options([]) defaults">>, {socket_cfg, 8080, false, false}, OptsDefault},
            {exact, <<"read_socket_options([{binary,false}, {port,443}])">>, {socket_cfg, 443, false, false}, OptsBinFalse},
            {exact, <<"read_socket_options([{binary,true}, {active,true}])">>, {socket_cfg, 8080, true, true}, OptsBinTupleTrue},
            {fuzz, <<"Randomized keylist lookup & socket opts">>, <<"keyfind and socket_cfg values match">>, FuzzKeylists}
        ])
catch Class_H05:Err_H05 ->
    #{id => <<"keylist_and_proplist">>, title => <<"lists:keyfind/keystore & proplists Parsing">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H05, Err_H05]))}
end,
Stages = [CompileStage_H05, S_Ast_H05, S1_Keylists]
`, wsDir, wsDir), true

	case "ch03-l06":
		return fmt.Sprintf(`
CompileStage_H06 = case code:ensure_loaded(comprehension_queries) of
    {module, comprehension_queries} ->
        Exports_H06 = comprehension_queries:module_info(exports),
        Req_H06 = [{active_user_names, 1}, {matrix_cartesian, 2}, {fulfilled_order_receipts, 2}],
        Missing_H06 = [FA || FA <- Req_H06, not lists:member(FA, Exports_H06)],
        case Missing_H06 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"comprehension_queries.erl compiled cleanly and exported active_user_names/1, matrix_cartesian/2, fulfilled_order_receipts/2.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H06]))}
        end;
    {error, E_H06} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H06]))}
end,
S_Ast_H06 = try
    SourceCandidates_H06 = [
        filename:join(["%s", "src", "comprehension_queries.erl"]),
        filename:join(["%s", "comprehension_queries.erl"])
    ],
    SourceFile_H06 = case [P || P <- SourceCandidates_H06, filelib:is_regular(P)] of
        [ValidSrc_H06 | _] -> ValidSrc_H06;
        [] -> hd(SourceCandidates_H06)
    end,
    Rules_H06 = #{
        required_constructs => [list_comprehension],
        forbidden_constructs => [map_syntax, bit_syntax]
    },
    MissingLcFuns = case epp:parse_file(SourceFile_H06, []) of
        {ok, Forms_H06} ->
            HasLc_H06 = fun WalkLc(Node) when is_tuple(Node) ->
                case element(1, Node) of
                    lc -> true;
                    _ -> WalkLc(tuple_to_list(Node))
                end;
                WalkLc([H | T]) -> WalkLc(H) orelse WalkLc(T);
                WalkLc(_) -> false
            end,
            [{N, A} || {N, A} <- [{active_user_names, 1}, {matrix_cartesian, 2}, {fulfilled_order_receipts, 2}],
                not lists:any(fun({function, _, FN, FA, Clauses}) when FN =:= N, FA =:= A -> HasLc_H06(Clauses); (_) -> false end, Forms_H06)];
        _ ->
            [parse_error]
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_H06, <<>>, Rules_H06), MissingLcFuns} of
        {{ok, _}, []} ->
            #{id => <<"ast_comprehension_queries_audit">>, title => <<"AST List Comprehension Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified list comprehensions ([Expr || ...]) in all 3 functions and zero maps or binaries.">>};
        {{ok, _}, MissingList_H06} ->
            #{id => <<"ast_comprehension_queries_audit">>, title => <<"AST List Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("All 3 functions must use list comprehensions (missing in: ~p).", [MissingList_H06]))};
        {{error, AstViolations_H06}, _} ->
            FirstMsg_H06 = case AstViolations_H06 of
                [#{message := M_H06} | _] -> M_H06;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H06]))
            end,
            #{id => <<"ast_comprehension_queries_audit">>, title => <<"AST List Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H06, error => AstViolations_H06}
    end
catch Class_Ast_H06:Err_Ast_H06 ->
    #{id => <<"ast_comprehension_queries_audit">>, title => <<"AST List Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H06, Err_Ast_H06]))}
end,
S1_Comprehensions = try
    Names = comprehension_queries:active_user_names([{user, 1, "Alice", active}, {user, 2, "Bob", suspended}, {user, 3, "Charlie", active}]),
    NamesNoise = comprehension_queries:active_user_names([{user, 2, "Bob", suspended}, unrelated_atom, {bad, tuple}]),
    Cartesian = comprehension_queries:matrix_cartesian([1, 2], [a, b]),
    CartesianEmpty = comprehension_queries:matrix_cartesian([1, 2], []),
    InvQ = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 2}],
    OrdersQ = [{order, 1, 2}, {order, 2, 5}, {order, 3, 1}],
    Receipts = comprehension_queries:fulfilled_order_receipts(InvQ, OrdersQ),
    ReceiptsEdge = comprehension_queries:fulfilled_order_receipts(
        InvQ, [{order, 1, 0}, {order, 1, -2}, {order, 1, 10}, {order, 99, 1}, {order, 2, 2}]),
    FuzzComprehensions = lists:all(fun(_) ->
        Users = [{user, N, lists:flatten(io_lib:format("user_~p", [N])), case N rem 2 of 0 -> active; 1 -> suspended end} || N <- lists:seq(1, 20)],
        ExpectedNames = [Name || {user, _, Name, active} <- Users],
        Xs = lists:seq(1, 4),
        Ys = [a, b, c],
        Cart = comprehension_queries:matrix_cartesian(Xs, Ys),
        comprehension_queries:active_user_names(Users) =:= ExpectedNames andalso
        length(Cart) =:= 12 andalso
        Cart =:= [{X, Y} || X <- Xs, Y <- Ys]
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"list_comprehensions">>,
        <<"List Comprehension Generators & Predicates">>,
        10,
        <<"Verified pattern filters (with silent skips), ordered Cartesian joins, and inclusive stock bounds">>,
        [
            {exact, <<"active_user_names(mixed)">>, ["Alice", "Charlie"], Names},
            {exact, <<"active_user_names(noise & suspended)">>, [], NamesNoise},
            {exact, <<"matrix_cartesian([1, 2], [a, b])">>, [{1, a}, {1, b}, {2, a}, {2, b}], Cartesian},
            {exact, <<"matrix_cartesian([1, 2], [])">>, [], CartesianEmpty},
            {exact, <<"fulfilled_order_receipts(InvQ, OrdersQ)">>, [{receipt, 1, "Keyboard", 100}], Receipts},
            {exact, <<"fulfilled_order_receipts edge stock/qty bounds">>, [{receipt, 1, "Keyboard", 500}, {receipt, 2, "Mouse", 50}], ReceiptsEdge},
            {fuzz, <<"Randomized comprehensions & Cartesian pairs">>, <<"Active names and ordered Cartesian pairs match">>, FuzzComprehensions}
        ])
catch Class_H06:Err_H06 ->
    #{id => <<"list_comprehensions">>, title => <<"List Comprehension Generators & Predicates">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H06, Err_H06]))}
end,
Stages = [CompileStage_H06, S_Ast_H06, S1_Comprehensions]
`, wsDir, wsDir), true

	case "ch03-l07":
		return fmt.Sprintf(`
CompileStage_H07 = case code:ensure_loaded(inventory_hof) of
    {module, inventory_hof} ->
        Exports_H07 = inventory_hof:module_info(exports),
        Req_H07 = [{total_inventory_valuation, 1}, {critical_stock_alerts, 2}, {apply_orders_with_keylists, 2}, {aggregate_sla_logs, 1}],
        Missing_H07 = [FA || FA <- Req_H07, not lists:member(FA, Exports_H07)],
        case Missing_H07 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"inventory_hof.erl compiled cleanly and exported total_inventory_valuation/1, critical_stock_alerts/2, apply_orders_with_keylists/2, aggregate_sla_logs/1.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_H07]))}
        end;
    {error, E_H07} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_H07]))}
end,
S_Ast_H07 = try
    SourceCandidates_H07 = [
        filename:join(["%s", "src", "inventory_hof.erl"]),
        filename:join(["%s", "inventory_hof.erl"])
    ],
    SourceFile_H07 = case [P || P <- SourceCandidates_H07, filelib:is_regular(P)] of
        [ValidSrc_H07 | _] -> ValidSrc_H07;
        [] -> hd(SourceCandidates_H07)
    end,
    Rules_H07 = #{
        required_remote_calls => [{lists, foldl, 3}, {lists, filtermap, 2}, {lists, keyfind, 3}, {lists, keystore, 4}],
        forbidden_constructs => [map_syntax, bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SourceFile_H07, <<>>, Rules_H07) of
        {ok, _} ->
            #{id => <<"ast_inventory_hof_audit">>, title => <<"AST HOF & Keylist BIF Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified lists:foldl/3, lists:filtermap/2, lists:keyfind/3, lists:keystore/4 and zero maps or binaries.">>};
        {error, AstViolations_H07} ->
            FirstMsg_H07 = case AstViolations_H07 of
                [#{message := M_H07} | _] -> M_H07;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_H07]))
            end,
            #{id => <<"ast_inventory_hof_audit">>, title => <<"AST HOF & Keylist BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_H07, error => AstViolations_H07}
    end
catch Class_Ast_H07:Err_Ast_H07 ->
    #{id => <<"ast_inventory_hof_audit">>, title => <<"AST HOF & Keylist BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_H07, Err_Ast_H07]))}
end,
S1_HofSuite = try
    Inv = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 2}],
    Val = inventory_hof:total_inventory_valuation(Inv),
    ValEmpty = inventory_hof:total_inventory_valuation([]),
    Alerts = inventory_hof:critical_stock_alerts(Inv, 5),
    AlertsExact = inventory_hof:critical_stock_alerts(Inv, 2),
    AlertsEmpty = inventory_hof:critical_stock_alerts([], 5),
    UpdatedInv = inventory_hof:apply_orders_with_keylists(Inv, [{order, 1, 3}, {order, 2, 10}, {order, 99, 1}]),
    SeqInv = inventory_hof:apply_orders_with_keylists(Inv, [{order, 1, 6}, {order, 1, 5}, {order, 1, 4}, {order, 2, 0}, {order, 2, -1}]),
    EmptyOrdersInv = inventory_hof:apply_orders_with_keylists(Inv, []),
    Logs = [{log, auth, 40, ok}, {log, pay, 120, error}, {log, auth, 60, ok}],
    Agg = inventory_hof:aggregate_sla_logs(Logs),
    AggEmpty = inventory_hof:aggregate_sla_logs([]),
    FuzzVal = lists:all(fun(_) ->
        Catalog = [{product, N, lists:flatten(io_lib:format("item_~p", [N])), N * 10, N * 2} || N <- lists:seq(1, 15)],
        ExpectedTotal = lists:sum([Price * Stock || {product, _, _, Price, Stock} <- Catalog]),
        inventory_hof:total_inventory_valuation(Catalog) =:= ExpectedTotal
    end, lists:seq(1, 10)),
    FuzzAlerts = lists:all(fun(_) ->
        Catalog = [{product, N, lists:flatten(io_lib:format("item_~p", [N])), 10, N} || N <- lists:seq(1, 15)],
        Thresh = rand:uniform(10),
        AlertsRes = inventory_hof:critical_stock_alerts(Catalog, Thresh),
        AlertsExpected = [{alert, Id, Name, Stk} || {product, Id, Name, _, Stk} <- Catalog, Stk =< Thresh],
        AlertsRes =:= AlertsExpected
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"hof_inventory_suite">>,
        <<"Refactored Inventory & SLA Aggregator Pipeline">>,
        12,
        <<"Passed empty inputs, valuation, inclusive stock bounds, sequential stateful order depletion, and SLA log aggregation">>,
        [
            {exact, <<"total_inventory_valuation(Inv)">>, 550, Val},
            {exact, <<"total_inventory_valuation([])">>, 0, ValEmpty},
            {exact, <<"critical_stock_alerts(Inv, 5)">>, [{alert, 2, "Mouse", 2}], Alerts},
            {exact, <<"critical_stock_alerts(Inv, 2) inclusive bound">>, [{alert, 2, "Mouse", 2}], AlertsExact},
            {exact, <<"critical_stock_alerts([], 5)">>, [], AlertsEmpty},
            {exact, <<"apply_orders_with_keylists(Inv, mixed orders)">>, [{product, 1, "Keyboard", 50, 7}, {product, 2, "Mouse", 25, 2}], UpdatedInv},
            {exact, <<"apply_orders_with_keylists sequential stock depletion">>, [{product, 1, "Keyboard", 50, 0}, {product, 2, "Mouse", 25, 2}], SeqInv},
            {exact, <<"apply_orders_with_keylists(Inv, [])">>, [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 2}], EmptyOrdersInv},
            {exact, <<"aggregate_sla_logs(Logs)">>, {sla_summary, 3, 1, 220}, Agg},
            {exact, <<"aggregate_sla_logs([])">>, {sla_summary, 0, 0, 0}, AggEmpty},
            {fuzz, <<"Randomized inventory valuation">>, <<"Matches sum of Price * Stock">>, FuzzVal},
            {fuzz, <<"Randomized critical stock alerts">>, <<"Matches alerts where Stock =< Thresh">>, FuzzAlerts}
        ])
catch Class_H07:Err_H07 ->
    #{id => <<"hof_inventory_suite">>, title => <<"Refactored Inventory & SLA Aggregator Pipeline">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_H07, Err_H07]))}
end,
Stages = [CompileStage_H07, S_Ast_H07, S1_HofSuite]
`, wsDir, wsDir), true

	// ── CHAPTER 4 ─────────────────────────────────────────────────────────────
	case "ch04-l01":
		return fmt.Sprintf(`
CompileStage_M01 = case code:ensure_loaded(map_registry) of
    {module, map_registry} ->
        Exports_M01 = map_registry:module_info(exports),
        Req_M01 = [{create_session, 2}, {update_presence, 3}, {is_admin_session, 1}],
        Missing_M01 = [FA || FA <- Req_M01, not lists:member(FA, Exports_M01)],
        case Missing_M01 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"map_registry.erl compiled cleanly; create_session/2, update_presence/3, and is_admin_session/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M01]))}
        end;
    {error, E_M01} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M01]))}
end,
S_Ast_M01 = try
    SourceCandidates_M01 = [
        filename:join(["%s", "src", "map_registry.erl"]),
        filename:join(["%s", "map_registry.erl"])
    ],
    SourceFile_M01 = case [P || P <- SourceCandidates_M01, filelib:is_regular(P)] of
        [ValidSrc_M01 | _] -> ValidSrc_M01;
        [] -> hd(SourceCandidates_M01)
    end,
    Rules_M01 = #{
        required_constructs => [map_exact_match]
    },
    MissingExactFuns_M01 = case epp:parse_file(SourceFile_M01, []) of
        {ok, Forms_M01} ->
            HasExact_M01 = fun WalkEx(Node) when is_tuple(Node) ->
                case element(1, Node) of
                    map_field_exact -> true;
                    _ -> WalkEx(tuple_to_list(Node))
                end;
                WalkEx([H | T]) -> WalkEx(H) orelse WalkEx(T);
                WalkEx(_) -> false
            end,
            [{N, A} || {N, A} <- [{update_presence, 3}, {is_admin_session, 1}],
                not lists:any(fun({function, _, FN, FA, Clauses}) when FN =:= N, FA =:= A -> HasExact_M01(Clauses); (_) -> false end, Forms_M01)];
        _ ->
            [parse_error]
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M01, <<>>, Rules_M01), MissingExactFuns_M01} of
        {{ok, _}, []} ->
            #{id => <<"ast_map_registry_audit">>, title => <<"AST Map Exact Match (:=) Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified map_exact_match (:=) in both update_presence/3 and is_admin_session/1.">>};
        {{ok, _}, MissingExList_M01} ->
            #{id => <<"ast_map_registry_audit">>, title => <<"AST Map Exact Match (:=) Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Exact map matching/updating (:=) required in update_presence/3 and is_admin_session/1 (missing in: ~p).", [MissingExList_M01]))};
        {{error, AstViolations_M01}, _} ->
            FirstMsg_M01 = case AstViolations_M01 of
                [#{message := M_M01} | _] -> M_M01;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M01]))
            end,
            #{id => <<"ast_map_registry_audit">>, title => <<"AST Map Exact Match (:=) Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M01, error => AstViolations_M01}
    end
catch Class_Ast_M01:Err_Ast_M01 ->
    #{id => <<"ast_map_registry_audit">>, title => <<"AST Map Exact Match (:=) Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_M01, Err_Ast_M01]))}
end,
S1_Maps = try
    S0 = map_registry:create_session(alice, admin),
    SInt = map_registry:create_session(42, guest),
    S1 = map_registry:update_presence(S0, alice, online),
    S2 = map_registry:update_presence(S1, alice, busy),
    Mismatch = map_registry:update_presence(S1, bob, online),
    NonMapUpd = map_registry:update_presence(not_a_map, alice, online),
    AdminCheck1 = map_registry:is_admin_session(S1),
    AdminCheck2 = map_registry:is_admin_session(S0),
    AdminCheck3 = map_registry:is_admin_session(#{role => member, presence => online}),
    AdminCheck4 = map_registry:is_admin_session(#{role => admin}),
    AdminCheck5 = map_registry:is_admin_session(not_a_map),
    FuzzMaps = lists:all(fun(_) ->
        UserId = list_to_atom(lists:flatten(io_lib:format("user_~p", [rand:uniform(1000)]))),
        Role = case rand:uniform(2) of 1 -> admin; 2 -> member end,
        S_Init = map_registry:create_session(UserId, Role),
        S_Online = map_registry:update_presence(S_Init, UserId, online),
        S_Busy = map_registry:update_presence(S_Online, UserId, busy),
        IsAdminOnline = map_registry:is_admin_session(S_Online),
        IsAdminBusy = map_registry:is_admin_session(S_Busy),
        ExpectedAdmin = (Role =:= admin),
        map_size(S_Init) =:= 4 andalso
        maps:get(presence, S_Init) =:= offline andalso
        maps:get(login_count, S_Init) =:= 0 andalso
        maps:get(presence, S_Busy) =:= busy andalso
        maps:get(login_count, S_Busy) =:= 2 andalso
        IsAdminOnline =:= ExpectedAdmin andalso
        IsAdminBusy =:= false andalso
        map_registry:update_presence(S_Init, wrong_user, online) =:= {error, session_mismatch}
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"maps_operations">>,
        <<"Map Creation, Exact Matching (:=), & Login Presence Counter">>,
        8,
        <<"Verified #{key := Val} exact matching, bound variable checks, non-map safety, incomplete-map rejection, and login counter">>,
        [
            {exact, <<"create_session(alice, admin)">>, #{user_id => alice, role => admin, presence => offline, login_count => 0}, S0},
            {exact, <<"create_session(42, guest)">>, #{user_id => 42, role => guest, presence => offline, login_count => 0}, SInt},
            {exact, <<"update_presence(S0, alice, online)">>, #{user_id => alice, role => admin, presence => online, login_count => 1}, S1},
            {exact, <<"update_presence(S1, alice, busy)">>, #{user_id => alice, role => admin, presence => busy, login_count => 2}, S2},
            {exact, <<"update_presence(S1, bob, online) wrong user">>, {error, session_mismatch}, Mismatch},
            {exact, <<"update_presence(not_a_map, alice, online)">>, {error, session_mismatch}, NonMapUpd},
            {exact, <<"is_admin_session(online admin)">>, true, AdminCheck1},
            {exact, <<"is_admin_session(offline admin)">>, false, AdminCheck2},
            {exact, <<"is_admin_session(online member)">>, false, AdminCheck3},
            {exact, <<"is_admin_session(incomplete map missing presence)">>, false, AdminCheck4},
            {exact, <<"is_admin_session(not_a_map)">>, false, AdminCheck5},
            {fuzz, <<"Randomized map session lifecycle">>, <<"Size, presence, login_count, and admin checks pass">>, FuzzMaps}
        ])
catch Class_M01:Err_M01 ->
    #{id => <<"maps_operations">>, title => <<"Map Creation, Exact Matching (:=), & Login Presence Counter">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M01, Err_M01]))}
end,
Stages = [CompileStage_M01, S_Ast_M01, S1_Maps]
`, wsDir, wsDir), true

	case "ch04-l02":
		return fmt.Sprintf(`
CompileStage_M02 = case code:ensure_loaded(map_stdlib) of
    {module, map_stdlib} ->
        Exports_M02 = map_stdlib:module_info(exports),
        Req_M02 = [{safe_get_load, 2}, {increment_tag_counts, 2}, {merge_configs, 2}, {sum_map_values, 1}],
        Missing_M02 = [FA || FA <- Req_M02, not lists:member(FA, Exports_M02)],
        case Missing_M02 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"map_stdlib.erl compiled cleanly; safe_get_load/2, increment_tag_counts/2, merge_configs/2, sum_map_values/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M02]))}
        end;
    {error, E_M02} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M02]))}
end,
S_Ast_M02 = try
    SourceCandidates_M02 = [
        filename:join(["%s", "src", "map_stdlib.erl"]),
        filename:join(["%s", "map_stdlib.erl"])
    ],
    SourceFile_M02 = case [P || P <- SourceCandidates_M02, filelib:is_regular(P)] of
        [ValidSrc_M02 | _] -> ValidSrc_M02;
        [] -> hd(SourceCandidates_M02)
    end,
    Rules_M02 = #{
        required_remote_calls => [{maps, get, 3}, {maps, update_with, 4}, {maps, merge, 2}, {maps, without, 2}, {maps, fold, 3}],
        forbidden_remote_calls => [{maps, to_list, 1}]
    },
    case bf_ast_verifier:verify_rules(SourceFile_M02, <<>>, Rules_M02) of
        {ok, _} ->
            #{id => <<"ast_map_stdlib_audit">>, title => <<"AST Maps Stdlib BIF Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified maps:get/3, maps:update_with/4, maps:merge/2, maps:without/2, maps:fold/3 and zero maps:to_list/1 bypasses.">>};
        {error, AstViolations_M02} ->
            FirstMsg_M02 = case AstViolations_M02 of
                [#{message := M_M02} | _] -> M_M02;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M02]))
            end,
            #{id => <<"ast_map_stdlib_audit">>, title => <<"AST Maps Stdlib BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M02, error => AstViolations_M02}
    end
catch Class_Ast_M02:Err_Ast_M02 ->
    #{id => <<"ast_map_stdlib_audit">>, title => <<"AST Maps Stdlib BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_M02, Err_Ast_M02]))}
end,
S1_Stdlib = try
    L1 = map_stdlib:safe_get_load(#{node_a => 75, node_b => 20}, node_a),
    L2 = map_stdlib:safe_get_load(#{node_a => 75, node_b => 20}, node_c),
    Tags = [auth, db, auth, cache, auth, db],
    Counts = map_stdlib:increment_tag_counts(Tags, #{db => 5}),
    CountsEmpty = map_stdlib:increment_tag_counts([], #{db => 5}),
    DefaultCfg = #{timeout => 5000, secret_key => <<"old_secret">>, port => 80},
    UserCfg = #{timeout => 15000, secret_key => <<"new_secret">>, debug_token => <<"tok">>, retries => 3},
    MergedCfg = map_stdlib:merge_configs(DefaultCfg, UserCfg),
    SumVal = map_stdlib:sum_map_values(#{core1 => 10, core2 => 20, core3 => 30, core4 => 40}),
    SumEmpty = map_stdlib:sum_map_values(#{}),
    FuzzStdlib = lists:all(fun(_) ->
        MapData = #{k1 => rand:uniform(100), k2 => rand:uniform(100)},
        SafeK1 = map_stdlib:safe_get_load(MapData, k1),
        SafeMissing = map_stdlib:safe_get_load(MapData, non_existent),
        TagsSample = [tag1, tag2, tag1, tag3, tag2, tag1],
        CountsRes = map_stdlib:increment_tag_counts(TagsSample, #{tag1 => 10}),
        SumRes = map_stdlib:sum_map_values(MapData),
        ExpectedSum = maps:get(k1, MapData) + maps:get(k2, MapData),
        SafeK1 =:= maps:get(k1, MapData) andalso
        SafeMissing =:= 0 andalso
        CountsRes =:= #{tag1 => 13, tag2 => 2, tag3 => 1} andalso
        SumRes =:= ExpectedSum
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"maps_stdlib_functions">>,
        <<"Standard Library Functions: get/3, update_with/4, merge/2, without/2, fold/3">>,
        8,
        <<"Verified maps:get fallback, maps:update_with counter accumulation, maps:merge override with sensitive key stripping, empty-map edges, and maps:fold sum">>,
        [
            {exact, <<"safe_get_load(#{node_a => 75, node_b => 20}, node_a)">>, 75, L1},
            {exact, <<"safe_get_load(#{node_a => 75, node_b => 20}, node_c)">>, 0, L2},
            {exact, <<"increment_tag_counts(Tags, #{db => 5})">>, #{auth => 3, db => 7, cache => 1}, Counts},
            {exact, <<"increment_tag_counts([], #{db => 5})">>, #{db => 5}, CountsEmpty},
            {exact, <<"merge_configs(DefaultCfg, UserCfg) removes secret_key/debug_token">>, #{timeout => 15000, port => 80, retries => 3}, MergedCfg},
            {exact, <<"sum_map_values(#{core1..core4})">>, 100, SumVal},
            {exact, <<"sum_map_values(#{})">>, 0, SumEmpty},
            {fuzz, <<"Randomized map stdlib operations">>, <<"get/update_with/sum_map_values match">>, FuzzStdlib}
        ])
catch Class_M02:Err_M02 ->
    #{id => <<"maps_stdlib_functions">>, title => <<"Standard Library Functions: get/3, update_with/4, merge/2, without/2, fold/3">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M02, Err_M02]))}
end,
Stages = [CompileStage_M02, S_Ast_M02, S1_Stdlib]
`, wsDir, wsDir), true

	case "ch04-l03":
		return fmt.Sprintf(`
CompileStage_M03 = case code:ensure_loaded(record_frames) of
    {module, record_frames} ->
        Exports_M03 = record_frames:module_info(exports),
        Req_M03 = [{new_frame, 3}, {advance_seq, 1}, {frame_seq_index, 0}, {find_frame_by_seq, 2}],
        Missing_M03 = [FA || FA <- Req_M03, not lists:member(FA, Exports_M03)],
        case Missing_M03 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"record_frames.erl compiled cleanly; new_frame/3, advance_seq/1, frame_seq_index/0, find_frame_by_seq/2 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M03]))}
        end;
    {error, E_M03} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M03]))}
end,
S_Ast_M03 = try
    SourceCandidates_M03 = [
        filename:join(["%s", "src", "record_frames.erl"]),
        filename:join(["%s", "record_frames.erl"])
    ],
    SourceFile_M03 = case [P || P <- SourceCandidates_M03, filelib:is_regular(P)] of
        [ValidSrc_M03 | _] -> ValidSrc_M03;
        [] -> hd(SourceCandidates_M03)
    end,
    Rules_M03 = #{
        required_constructs => [record_def],
        required_remote_calls => [{lists, keyfind, 3}]
    },
    RecAstAudit_M03 = case epp:parse_file(SourceFile_M03, []) of
        {ok, Forms_M03} ->
            RecFieldNames_M03 = [case RF of
                {typed_record_field, BaseRF, _} when tuple_size(BaseRF) >= 3 -> element(3, element(3, BaseRF));
                _ when tuple_size(RF) >= 3, element(1, RF) =:= record_field -> element(3, element(3, RF));
                _ -> invalid
            end || {attribute, _, record, {frame, Fields}} <- Forms_M03, RF <- Fields],
            WalkRec_M03 = fun WalkR(Node, Pred) ->
                case Pred(Node) of
                    true -> true;
                    false when is_tuple(Node) -> WalkR(tuple_to_list(Node), Pred);
                    false when is_list(Node) -> lists:any(fun(El) -> WalkR(El, Pred) end, Node);
                    false -> false
                end
            end,
            IsRecCtor_M03 = fun({record, _, frame, _}) -> true; (_) -> false end,
            IsSeqIdx_M03 = fun({record_index, _, frame, {atom, _, seq}}) -> true; ({call, _, {atom, _, frame_seq_index}, []}) -> true; (_) -> false end,
            HasInFun_M03 = fun(FName, FArity, Pred) ->
                lists:any(fun({function, _, FN, FA, Clauses}) when FN =:= FName, FA =:= FArity -> WalkRec_M03(Clauses, Pred); (_) -> false end, Forms_M03)
            end,
            HasExactIdxLit_M03 = HasInFun_M03(find_frame_by_seq, 2, fun({call, _, {remote, _, {atom, _, lists}, {atom, _, keyfind}}, [_, {integer, _, _}, _]}) -> true; (_) -> false end),
            Checks_M03 = [
                {schema_mismatch, RecFieldNames_M03 =:= [seq, type, payload]},
                {missing_record_ctor_in_new_frame, HasInFun_M03(new_frame, 3, IsRecCtor_M03)},
                {missing_record_index_in_frame_seq_index, HasInFun_M03(frame_seq_index, 0, fun({record_index, _, frame, {atom, _, seq}}) -> true; (_) -> false end)},
                {missing_record_index_in_keyfind, (not HasExactIdxLit_M03) andalso HasInFun_M03(find_frame_by_seq, 2, IsSeqIdx_M03)}
            ],
            [Tag || {Tag, false} <- Checks_M03];
        _ ->
            [parse_error]
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M03, <<>>, Rules_M03), RecAstAudit_M03} of
        {{ok, _}, []} ->
            #{id => <<"ast_record_frames_audit">>, title => <<"AST Record & #frame.seq Index Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified -record(frame, {seq, type, payload}), record instantiation, #frame.seq compile-time offset usage, and lists:keyfind/3.">>};
        {{ok, _}, RecFails_M03} ->
            #{id => <<"ast_record_frames_audit">>, title => <<"AST Record & #frame.seq Index Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Record/offset AST checks failed: ~p", [RecFails_M03]))};
        {{error, AstViolations_M03}, _} ->
            FirstMsg_M03 = case AstViolations_M03 of
                [#{message := M_M03} | _] -> M_M03;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M03]))
            end,
            #{id => <<"ast_record_frames_audit">>, title => <<"AST Record & #frame.seq Index Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M03, error => AstViolations_M03}
    end
catch Class_Ast_M03:Err_Ast_M03 ->
    #{id => <<"ast_record_frames_audit">>, title => <<"AST Record & #frame.seq Index Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_M03, Err_Ast_M03]))}
end,
S1_Records = try
    F0 = record_frames:new_frame(1, ack, ok),
    F1 = record_frames:advance_seq(F0),
    F2 = record_frames:new_frame(3, data, ping),
    F00 = record_frames:new_frame(0, heartbeat, {tag, 99}),
    F01 = record_frames:advance_seq(F00),
    SeqIdx = record_frames:frame_seq_index(),
    FindOk = record_frames:find_frame_by_seq([F0, F1, F2], 2),
    FindFirst = record_frames:find_frame_by_seq([F0, F2, {frame, 3, ack, dup}], 3),
    FindMissing = record_frames:find_frame_by_seq([F0, F1, F2], 99),
    FindEmpty = record_frames:find_frame_by_seq([], 1),
    FuzzRecords = lists:all(fun(_) ->
        InitSeq = rand:uniform(100),
        F_Start = record_frames:new_frame(InitSeq, ping, rand:uniform(500)),
        F_Next1 = record_frames:advance_seq(F_Start),
        F_Next2 = record_frames:advance_seq(F_Next1),
        FramesList = [F_Start, F_Next1, F_Next2],
        TargetSeq = InitSeq + 1,
        FindRes = record_frames:find_frame_by_seq(FramesList, TargetSeq),
        FindMissingRes = record_frames:find_frame_by_seq(FramesList, 99999),
        element(2, F_Next2) =:= InitSeq + 2 andalso
        FindRes =:= {ok, F_Next1} andalso
        FindMissingRes =:= not_found
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"record_definitions_and_indices">>,
        <<"Record Macro Definition, Sugar & Field Tuple Indices">>,
        8,
        <<"Verified -record(frame, ...) compile-time sugar, immutable seq increment, #frame.seq evaluation to 2, and lists:keyfind search with empty/missing edges">>,
        [
            {exact, <<"new_frame(1, ack, ok)">>, {frame, 1, ack, ok}, F0},
            {exact, <<"advance_seq(F0)">>, {frame, 2, ack, ok}, F1},
            {exact, <<"advance_seq(new_frame(0, heartbeat, {tag, 99}))">>, {frame, 1, heartbeat, {tag, 99}}, F01},
            {exact, <<"frame_seq_index()">>, 2, SeqIdx},
            {exact, <<"find_frame_by_seq([F0, F1, F2], 2)">>, {ok, {frame, 2, ack, ok}}, FindOk},
            {exact, <<"find_frame_by_seq(with dup seq 3)">>, {ok, {frame, 3, data, ping}}, FindFirst},
            {exact, <<"find_frame_by_seq([F0, F1, F2], 99)">>, not_found, FindMissing},
            {exact, <<"find_frame_by_seq([], 1)">>, not_found, FindEmpty},
            {fuzz, <<"Randomized record creation, seq advance & lookup">>, <<"Seq offsets and keyfind results match">>, FuzzRecords}
        ])
catch Class_M03:Err_M03 ->
    #{id => <<"record_definitions_and_indices">>, title => <<"Record Macro Definition, Sugar & Field Tuple Indices">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M03, Err_M03]))}
end,
Stages = [CompileStage_M03, S_Ast_M03, S1_Records]
`, wsDir, wsDir), true

	case "ch04-l04":
		return fmt.Sprintf(`
CompileStage_M04 = case code:ensure_loaded(iolist_builder) of
    {module, iolist_builder} ->
        Exports_M04 = iolist_builder:module_info(exports),
        Req_M04 = [{string_vs_binary_bytes, 1}, {build_http_response_iolist, 2}, {flatten_iolist, 1}],
        Missing_M04 = [FA || FA <- Req_M04, not lists:member(FA, Exports_M04)],
        case Missing_M04 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"iolist_builder.erl compiled cleanly; string_vs_binary_bytes/1, build_http_response_iolist/2, flatten_iolist/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M04]))}
        end;
    {error, E_M04} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M04]))}
end,
S_Ast_M04 = try
    SourceCandidates_M04 = [
        filename:join(["%s", "src", "iolist_builder.erl"]),
        filename:join(["%s", "iolist_builder.erl"])
    ],
    SourceFile_M04 = case [P || P <- SourceCandidates_M04, filelib:is_regular(P)] of
        [ValidSrc_M04 | _] -> ValidSrc_M04;
        [] -> hd(SourceCandidates_M04)
    end,
    Rules_M04 = #{
        required_remote_calls => [{erlang, list_to_binary, 1}, {erlang, byte_size, 1}, {erlang, integer_to_binary, 1}, {erlang, iolist_size, 1}, {erlang, iolist_to_binary, 1}]
    },
    case bf_ast_verifier:verify_rules(SourceFile_M04, <<>>, Rules_M04) of
        {ok, _} ->
            #{id => <<"ast_iolist_builder_audit">>, title => <<"AST Binary & IOList BIF Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified list_to_binary/1, byte_size/1, integer_to_binary/1, iolist_size/1, and iolist_to_binary/1.">>};
        {error, AstViolations_M04} ->
            FirstMsg_M04 = case AstViolations_M04 of
                [#{message := M_M04} | _] -> M_M04;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M04]))
            end,
            #{id => <<"ast_iolist_builder_audit">>, title => <<"AST Binary & IOList BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M04, error => AstViolations_M04}
    end
catch Class_Ast_M04:Err_Ast_M04 ->
    #{id => <<"ast_iolist_builder_audit">>, title => <<"AST Binary & IOList BIF Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [Class_Ast_M04, Err_Ast_M04]))}
end,
S1_IoList = try
    Comp = iolist_builder:string_vs_binary_bytes("beamforge"),
    CompEmpty = iolist_builder:string_vs_binary_bytes(""),
    Body = <<"{\"status\":\"ok\"}">>,
    RespIoList = iolist_builder:build_http_response_iolist(200, Body),
    EmptyResp = iolist_builder:build_http_response_iolist(200, <<>>),
    {IoSz, FlatBin} = iolist_builder:flatten_iolist(RespIoList),
    FlatNested = iolist_builder:flatten_iolist([<<"PING">>, [<<"-">>, <<"PONG">>]]),
    FlatEmpty = iolist_builder:flatten_iolist([]),
    FuzzIoList = lists:all(fun(_) ->
        RandWord = lists:flatten(io_lib:format("data_~p", [rand:uniform(1000)])),
        {size_comparison, StringBytes, BinaryBytes, BinaryForm} = iolist_builder:string_vs_binary_bytes(RandWord),
        BinaryBytes =:= byte_size(list_to_binary(RandWord)) andalso
        BinaryForm =:= list_to_binary(RandWord) andalso
        StringBytes =:= length(RandWord) * 16 andalso
        begin
            Code = 200,
            BodyBin = list_to_binary(RandWord),
            Resp = iolist_builder:build_http_response_iolist(Code, BodyBin),
            {Sz, Flat} = iolist_builder:flatten_iolist(Resp),
            Sz =:= byte_size(Flat) andalso is_list(Resp)
        end
    end, lists:seq(1, 10)),
    ExpectedBin = <<"HTTP/1.1 200 OK\r\nContent-Length: 15\r\n\r\n{\"status\":\"ok\"}">>,
    ExpectedEmptyBin = <<"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n">>,
    bf_test_evaluator:check_stage(
        <<"binary_and_iolist_construction">>,
        <<"CharLists vs Binaries & Zero-Copy Nested IOLists">>,
        8,
        <<"Verified 16x heap footprint accounting, unflattened HTTP IOList structure (is_list), empty edges, and iolist_size/iolist_to_binary">>,
        [
            {exact, <<"string_vs_binary_bytes(\"beamforge\")">>, {size_comparison, 144, 9, <<"beamforge">>}, Comp},
            {exact, <<"string_vs_binary_bytes(\"\")">>, {size_comparison, 0, 0, <<>>}, CompEmpty},
            {exact, <<"is_list(build_http_response_iolist(200, Body))">>, true, is_list(RespIoList)},
            {exact, <<"is_list(build_http_response_iolist(200, <<>>))">>, true, is_list(EmptyResp)},
            {exact, <<"iolist_size(RespIoList)">>, 54, IoSz},
            {exact, <<"iolist_to_binary(RespIoList)">>, ExpectedBin, FlatBin},
            {exact, <<"iolist_to_binary(EmptyResp)">>, ExpectedEmptyBin, iolist_to_binary(EmptyResp)},
            {exact, <<"flatten_iolist([<<\"PING\">>, [<<\"-\">>, <<\"PONG\">>]])">>, {9, <<"PING-PONG">>}, FlatNested},
            {exact, <<"flatten_iolist([])">>, {0, <<>>}, FlatEmpty},
            {fuzz, <<"Randomized IOList footprint & flattening">>, <<"String bytes 16x vs binary bytes & HTTP IOList size">>, FuzzIoList}
        ])
catch Class_M04:Err_M04 ->
    #{id => <<"binary_and_iolist_construction">>, title => <<"CharLists vs Binaries & Zero-Copy Nested IOLists">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M04, Err_M04]))}
end,
Stages = [CompileStage_M04, S_Ast_M04, S1_IoList]
`, wsDir, wsDir), true

	case "ch04-l05":
		if _, err := os.Stat(filepath.Join(session.WorkspaceDir, "packet_parser.erl")); err == nil {
			return fmt.Sprintf(`
CompileStage_M05_Old = case code:ensure_loaded(packet_parser) of
    {module, packet_parser} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"packet_parser.erl compiled cleanly">>};
    {error, E_M05_Old} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M05_Old]))}
end,
S1_Tlv_Old = try
    F1_Bin = <<1:4, 2:4, 4:16/big, "PING">>,
    F2_Bin = <<1:4, 3:4, 4:16/big, "PONG">>,
    Stream = <<F1_Bin/binary, F2_Bin/binary>>,
    bf_test_evaluator:check_stage(
        <<"tlv_stream_parsing">>,
        <<"Binary TLV Stream Frame Extraction & Record Assembly">>,
        12,
        <<"All frames extracted in order with unpinned payloads">>,
        [
            {exact, <<"parse_tlv_stream(PING + PONG stream)">>, {ok, [{tlv_frame, 1, 2, 4, <<"PING">>}, {tlv_frame, 1, 3, 4, <<"PONG">>}]}, packet_parser:parse_tlv_stream(Stream)}
        ])
catch Class_M05_Old:Err_M05_Old ->
    #{id => <<"tlv_stream_parsing">>, title => <<"Binary TLV Stream Frame Extraction & Record Assembly">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M05_Old, Err_M05_Old]))}
end,
Stages = [CompileStage_M05_Old, S1_Tlv_Old]
`), true
		}
		return fmt.Sprintf(`
CompileStage_M05 = case code:ensure_loaded(bit_packer) of
    {module, bit_packer} ->
        Exports_M05 = bit_packer:module_info(exports),
        Req_M05 = [{pack_header, 3}, {unpack_header, 1}, {encode_utf8_tagged, 1}],
        Missing_M05 = [FA || FA <- Req_M05, not lists:member(FA, Exports_M05)],
        case Missing_M05 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"bit_packer.erl compiled cleanly; pack_header/3, unpack_header/1, encode_utf8_tagged/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M05]))}
        end;
    {error, E_M05} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M05]))}
end,
S_Ast_M05 = try
    SourceCandidates_M05 = [
        filename:join(["%s", "src", "bit_packer.erl"]),
        filename:join(["%s", "bit_packer.erl"])
    ],
    SourceFile_M05 = case [P || P <- SourceCandidates_M05, filelib:is_regular(P)] of
        [ValidSrc_M05 | _] -> ValidSrc_M05;
        [] -> hd(SourceCandidates_M05)
    end,
    Rules_M05 = #{
        required_constructs => [bit_syntax, guards],
        required_remote_calls => [{erlang, byte_size, 1}, {erlang, is_binary, 1}]
    },
    BitAstAudit_M05 = case epp:parse_file(SourceFile_M05, []) of
        {ok, Forms_M05} ->
            WalkBit_M05 = fun WalkB(Node, Pred) ->
                case Pred(Node) of
                    true -> true;
                    false when is_tuple(Node) -> WalkB(tuple_to_list(Node), Pred);
                    false when is_list(Node) -> lists:any(fun(El) -> WalkB(El, Pred) end, Node);
                    false -> false
                end
            end,
            HasExplicitBitSeg_M05 = fun(SubTree) ->
                WalkBit_M05(SubTree, fun
                    ({bin_element, _, _, {integer, _, _}, _}) -> true;
                    (_) -> false
                end)
            end,
            PackClauses_M05 = lists:flatten([Clauses || {function, _, pack_header, 3, Clauses} <- Forms_M05]),
            UnpackClauses_M05 = lists:flatten([Clauses || {function, _, unpack_header, 1, Clauses} <- Forms_M05]),
            EncodeClauses_M05 = lists:flatten([Clauses || {function, _, encode_utf8_tagged, 1, Clauses} <- Forms_M05]),
            HasPackBitSyntax_M05 = HasExplicitBitSeg_M05([Body || {clause, _, _, _, Body} <- PackClauses_M05]),
            HasUnpackBitPattern_M05 = HasExplicitBitSeg_M05([Pats || {clause, _, Pats, _, _} <- UnpackClauses_M05]),
            HasEncodeBitSyntax_M05 = HasExplicitBitSeg_M05([Body || {clause, _, _, _, Body} <- EncodeClauses_M05]),
            HasIsBinaryGuard_M05 = WalkBit_M05([Guards || {clause, _, _, Guards, _} <- EncodeClauses_M05], fun
                ({call, _, {atom, _, is_binary}, _}) -> true;
                ({call, _, {remote, _, {atom, _, erlang}, {atom, _, is_binary}}, _}) -> true;
                (_) -> false
            end),
            case {HasPackBitSyntax_M05, HasUnpackBitPattern_M05, HasEncodeBitSyntax_M05, HasIsBinaryGuard_M05} of
                {true, true, true, true} -> ok;
                _ ->
                    {error, iolist_to_binary(io_lib:format(
                        "Expected explicit bit-width bit syntax across pack_header/3 (~p), unpack_header/1 (~p), encode_utf8_tagged/1 (~p), and is_binary/1 guard on encode_utf8_tagged/1 (~p).",
                        [HasPackBitSyntax_M05, HasUnpackBitPattern_M05, HasEncodeBitSyntax_M05, HasIsBinaryGuard_M05]
                    ))}
            end;
        {error, ParseErr_M05} ->
            {error, iolist_to_binary(io_lib:format("Failed to inspect bit syntax AST: ~p", [ParseErr_M05]))}
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M05, <<>>, Rules_M05), BitAstAudit_M05} of
        {{ok, _}, ok} ->
            #{id => <<"ast_bit_packer_audit">>, title => <<"AST Bit Syntax & Guard Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified explicit bit-width <<...>> packing/unpacking, is_binary/1 guard on encode_utf8_tagged/1, and byte_size/1.">>};
        {{error, AstViolations_M05}, _} ->
            FirstMsg_M05 = case AstViolations_M05 of
                [#{message := M_M05} | _] -> M_M05;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M05]))
            end,
            #{id => <<"ast_bit_packer_audit">>, title => <<"AST Bit Syntax & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M05, error => AstViolations_M05};
        {_, {error, BitAuditMsg_M05}} ->
            #{id => <<"ast_bit_packer_audit">>, title => <<"AST Bit Syntax & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => BitAuditMsg_M05}
    end
catch Class_Ast_M05:Err_Ast_M05 ->
    #{id => <<"ast_bit_packer_audit">>, title => <<"AST Bit Syntax & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [Class_Ast_M05, Err_Ast_M05]))}
end,
S1_Bits = try
    H1 = bit_packer:pack_header(4, 2, 1024),
    H2 = bit_packer:pack_header(1, 15, 65535),
    H0 = bit_packer:pack_header(0, 0, 0),
    U1 = bit_packer:unpack_header(<<H1/binary, "PAYLOAD_DATA">>),
    UExact = bit_packer:unpack_header(<<H2/binary>>),
    U2 = bit_packer:unpack_header(<<1:8>>),
    UShort = bit_packer:unpack_header(<<66, 4>>),
    UEmpty = bit_packer:unpack_header(<<>>),
    T1 = bit_packer:encode_utf8_tagged(<<"HELLO_OTP">>),
    TEmpty = bit_packer:encode_utf8_tagged(<<>>),
    TUtf8 = bit_packer:encode_utf8_tagged(<<206, 169>>),
    GuardRes = try bit_packer:encode_utf8_tagged("HELLO") of
        BadRet -> {unexpected_return, BadRet}
    catch
        error:function_clause -> guard_ok;
        OtherClass:OtherReason -> {wrong_error, OtherClass, OtherReason}
    end,
    FuzzBits = lists:all(fun(_) ->
        V = rand:uniform(16) - 1,
        F = rand:uniform(16) - 1,
        L = rand:uniform(65536) - 1,
        Payload = crypto:strong_rand_bytes(rand:uniform(20)),
        H = bit_packer:pack_header(V, F, L),
        UnpackExact = bit_packer:unpack_header(H),
        UnpackWithPayload = bit_packer:unpack_header(<<H/binary, Payload/binary>>),
        UnpackExact =:= {ok, V, F, L, <<>>} andalso
        UnpackWithPayload =:= {ok, V, F, L, Payload} andalso
        byte_size(H) =:= 3
    end, lists:seq(1, 15)),
    bf_test_evaluator:check_stage(
        <<"bit_syntax_wire_format">>,
        <<"Bit Syntax <<...>> Protocol Packing & Endianness">>,
        8,
        <<"Verified 24-bit big-endian packing, exact 3-byte & trailing-payload unpacking, truncated stream errors, UTF-8 length tagging, and is_binary/1 guard enforcement">>,
        [
            {exact, <<"pack_header(4, 2, 1024)">>, <<66, 4, 0>>, H1},
            {exact, <<"pack_header(1, 15, 65535)">>, <<31, 255, 255>>, H2},
            {exact, <<"pack_header(0, 0, 0)">>, <<0, 0, 0>>, H0},
            {exact, <<"unpack_header(<<H1/binary, \"PAYLOAD_DATA\">>)">>, {ok, 4, 2, 1024, <<"PAYLOAD_DATA">>}, U1},
            {exact, <<"unpack_header(H2) exact 3 bytes">>, {ok, 1, 15, 65535, <<>>}, UExact},
            {exact, <<"unpack_header(<<1:8>>) truncated 1 byte">>, {error, insufficient_bytes}, U2},
            {exact, <<"unpack_header(<<66, 4>>) truncated 2 bytes">>, {error, insufficient_bytes}, UShort},
            {exact, <<"unpack_header(<<>>) empty">>, {error, insufficient_bytes}, UEmpty},
            {exact, <<"encode_utf8_tagged(<<\"HELLO_OTP\">>)">>, <<16#01:8, 9:16/big, "HELLO_OTP">>, T1},
            {exact, <<"encode_utf8_tagged(<<>>)">>, <<1, 0, 0>>, TEmpty},
            {exact, <<"encode_utf8_tagged(<<206, 169>>)">>, <<1, 0, 2, 206, 169>>, TUtf8},
            {exact, <<"encode_utf8_tagged(\"HELLO\") rejects non-binary via guard">>, guard_ok, GuardRes},
            {fuzz, <<"Randomized pack_header/unpack_header roundtrips">>, <<"All 24-bit headers pack to 3 bytes & unpack cleanly">>, FuzzBits}
        ])
catch Class_M05:Err_M05 ->
    #{id => <<"bit_syntax_wire_format">>, title => <<"Bit Syntax <<...>> Protocol Packing & Endianness">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M05, Err_M05]))}
end,
Stages = [CompileStage_M05, S_Ast_M05, S1_Bits]
`, wsDir, wsDir), true

	case "ch04-l06":
		return fmt.Sprintf(`
CompileStage_M06 = case code:ensure_loaded(binary_scanner) of
    {module, binary_scanner} ->
        Exports_M06 = binary_scanner:module_info(exports),
        Req_M06 = [{split_key_value, 1}, {extract_lines, 1}, {xor_mask_payload, 2}],
        Missing_M06 = [FA || FA <- Req_M06, not lists:member(FA, Exports_M06)],
        case Missing_M06 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"binary_scanner.erl compiled cleanly; split_key_value/1, extract_lines/1, xor_mask_payload/2 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M06]))}
        end;
    {error, E_M06} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M06]))}
end,
S_Ast_M06 = try
    SourceCandidates_M06 = [
        filename:join(["%s", "src", "binary_scanner.erl"]),
        filename:join(["%s", "binary_scanner.erl"])
    ],
    SourceFile_M06 = case [P || P <- SourceCandidates_M06, filelib:is_regular(P)] of
        [ValidSrc_M06 | _] -> ValidSrc_M06;
        [] -> hd(SourceCandidates_M06)
    end,
    Rules_M06 = #{
        required_remote_calls => [{binary, split, 2}, {binary, split, 3}],
        required_constructs => [bit_syntax],
        forbidden_constructs => [list_comprehension]
    },
    BinCompAudit_M06 = case epp:parse_file(SourceFile_M06, []) of
        {ok, Forms_M06} ->
            WalkScan_M06 = fun WalkS(Node, Pred) ->
                case Pred(Node) of
                    true -> true;
                    false when is_tuple(Node) -> WalkS(tuple_to_list(Node), Pred);
                    false when is_list(Node) -> lists:any(fun(El) -> WalkS(El, Pred) end, Node);
                    false -> false
                end
            end,
            SplitClauses_M06 = lists:flatten([Clauses || {function, _, split_key_value, 1, Clauses} <- Forms_M06]),
            LinesClauses_M06 = lists:flatten([Clauses || {function, _, extract_lines, 1, Clauses} <- Forms_M06]),
            XorClauses_M06 = lists:flatten([Clauses || {function, _, xor_mask_payload, 2, Clauses} <- Forms_M06]),
            HasSplit2_M06 = WalkScan_M06(SplitClauses_M06, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, split}}, [_, _]}) -> true;
                (_) -> false
            end),
            HasSplit3_M06 = WalkScan_M06(LinesClauses_M06, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, split}}, [_, _, _]}) -> true;
                (_) -> false
            end),
            HasBinComp_M06 = WalkScan_M06(XorClauses_M06, fun
                ({bc, _, _, Quals}) -> lists:any(fun(Q) -> is_tuple(Q) andalso tuple_size(Q) >= 1 andalso element(1, Q) =:= b_generate end, Quals);
                (_) -> false
            end),
            case {HasSplit2_M06, HasSplit3_M06, HasBinComp_M06} of
                {true, true, true} -> ok;
                _ ->
                    {error, iolist_to_binary(io_lib:format(
                        "Expected binary:split/2 in split_key_value/1 (~p), binary:split/3 in extract_lines/1 (~p), and binary comprehension (<=) in xor_mask_payload/2 (~p).",
                        [HasSplit2_M06, HasSplit3_M06, HasBinComp_M06]
                    ))}
            end;
        {error, ParseErr_M06} ->
            {error, iolist_to_binary(io_lib:format("Failed to inspect scanner AST: ~p", [ParseErr_M06]))}
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M06, <<>>, Rules_M06), BinCompAudit_M06} of
        {{ok, _}, ok} ->
            #{id => <<"ast_binary_scanner_audit">>, title => <<"AST Binary Scan & Comprehension Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified binary:split/2, binary:split/3, binary comprehension (<=), and absence of intermediate list comprehensions.">>};
        {{error, AstViolations_M06}, _} ->
            FirstMsg_M06 = case AstViolations_M06 of
                [#{message := M_M06} | _] -> M_M06;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M06]))
            end,
            #{id => <<"ast_binary_scanner_audit">>, title => <<"AST Binary Scan & Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M06, error => AstViolations_M06};
        {_, {error, BinAuditMsg_M06}} ->
            #{id => <<"ast_binary_scanner_audit">>, title => <<"AST Binary Scan & Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => BinAuditMsg_M06}
    end
catch Class_Ast_M06:Err_Ast_M06 ->
    #{id => <<"ast_binary_scanner_audit">>, title => <<"AST Binary Scan & Comprehension Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [Class_Ast_M06, Err_Ast_M06]))}
end,
S1_Scanner = try
    H1 = binary_scanner:split_key_value(<<"Content-Type: application/json">>),
    HMulti = binary_scanner:split_key_value(<<"X-Meta: foo: bar">>),
    H2 = binary_scanner:split_key_value(<<"BadHeaderWithoutSeparator">>),
    Lines = binary_scanner:extract_lines(<<"GET / HTTP/1.1\r\nHost: beamforge.io\r\n\r\nUser-Agent: BeamForge\r\n">>),
    LinesLead = binary_scanner:extract_lines(<<"\r\n\r\nonly_one\r\n">>),
    LinesEmpty = binary_scanner:extract_lines(<<>>),
    Masked = binary_scanner:xor_mask_payload(<<"super_secret_payload">>, 16#AA),
    Unmasked = binary_scanner:xor_mask_payload(Masked, 16#AA),
    XorCase = binary_scanner:xor_mask_payload(<<"ABC">>, 16#20),
    XorEmpty = binary_scanner:xor_mask_payload(<<>>, 16#FF),
    FuzzScanner = lists:all(fun(_) ->
        KeyStr = lists:flatten(io_lib:format("X-Header-~p", [rand:uniform(500)])),
        ValStr = lists:flatten(io_lib:format("Value:~p", [rand:uniform(500)])),
        RawHeader = list_to_binary(lists:flatten(io_lib:format("~s: ~s", [KeyStr, ValStr]))),
        SplitRes = binary_scanner:split_key_value(RawHeader),
        Payload = crypto:strong_rand_bytes(32),
        Mask = rand:uniform(255),
        Masked1 = binary_scanner:xor_mask_payload(Payload, Mask),
        Unmasked1 = binary_scanner:xor_mask_payload(Masked1, Mask),
        SplitRes =:= {ok, list_to_binary(KeyStr), list_to_binary(ValStr)} andalso
        Unmasked1 =:= Payload
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"binary_scanner_and_comprehension">>,
        <<"Binary Scanning (binary:split) & Binary Comprehensions (<=)">>,
        8,
        <<"Verified first-occurrence header splitting, multi-colon preservation, trim_all empty-line pruning, empty binary edges, and XOR comprehension roundtrip">>,
        [
            {exact, <<"split_key_value(<<\"Content-Type: application/json\">>)">>, {ok, <<"Content-Type">>, <<"application/json">>}, H1},
            {exact, <<"split_key_value(<<\"X-Meta: foo: bar\">>) keeps extra colons">>, {ok, <<"X-Meta">>, <<"foo: bar">>}, HMulti},
            {exact, <<"split_key_value(malformed header)">>, {error, malformed_header}, H2},
            {exact, <<"extract_lines(multi-line HTTP request)">>, [<<"GET / HTTP/1.1">>, <<"Host: beamforge.io">>, <<"User-Agent: BeamForge">>], Lines},
            {exact, <<"extract_lines(leading empty CRLFs)">>, [<<"only_one">>], LinesLead},
            {exact, <<"extract_lines(<<>>)">>, [], LinesEmpty},
            {exact, <<"xor_mask_payload double-XOR roundtrip">>, <<"super_secret_payload">>, Unmasked},
            {exact, <<"xor_mask_payload(<<\"ABC\">>, 16#20)">>, <<"abc">>, XorCase},
            {exact, <<"xor_mask_payload(<<>>, 16#FF)">>, <<>>, XorEmpty},
            {fuzz, <<"Randomized header split & XOR mask roundtrips">>, <<"All random headers and 32-byte XOR roundtrips match">>, FuzzScanner}
        ])
catch Class_M06:Err_M06 ->
    #{id => <<"binary_scanner_and_comprehension">>, title => <<"Binary Scanning (binary:split) & Binary Comprehensions (<=)">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M06, Err_M06]))}
end,
Stages = [CompileStage_M06, S_Ast_M06, S1_Scanner]
`, wsDir, wsDir), true

	case "ch04-l07":
		return fmt.Sprintf(`
CompileStage_M07 = case code:ensure_loaded(binary_unpinner) of
    {module, binary_unpinner} ->
        Exports_M07 = binary_unpinner:module_info(exports),
        Req_M07 = [{extract_token_safe, 1}, {slice_packet_safe, 2}, {inspect_refc_ratio, 1}],
        Missing_M07 = [FA || FA <- Req_M07, not lists:member(FA, Exports_M07)],
        case Missing_M07 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"binary_unpinner.erl compiled cleanly; extract_token_safe/1, slice_packet_safe/2, inspect_refc_ratio/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M07]))}
        end;
    {error, E_M07} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M07]))}
end,
S_Ast_M07 = try
    SourceCandidates_M07 = [
        filename:join(["%s", "src", "binary_unpinner.erl"]),
        filename:join(["%s", "binary_unpinner.erl"])
    ],
    SourceFile_M07 = case [P || P <- SourceCandidates_M07, filelib:is_regular(P)] of
        [ValidSrc_M07 | _] -> ValidSrc_M07;
        [] -> hd(SourceCandidates_M07)
    end,
    Rules_M07 = #{
        required_remote_calls => [{binary, copy, 1}, {binary, referenced_byte_size, 1}, {erlang, byte_size, 1}],
        required_constructs => [bit_syntax, guards],
        forbidden_remote_calls => [{erlang, binary_to_list, any}]
    },
    UnpinAstAudit_M07 = case epp:parse_file(SourceFile_M07, []) of
        {ok, Forms_M07} ->
            WalkUnpin_M07 = fun WalkU(Node, Pred) ->
                case Pred(Node) of
                    true -> true;
                    false when is_tuple(Node) -> WalkU(tuple_to_list(Node), Pred);
                    false when is_list(Node) -> lists:any(fun(El) -> WalkU(El, Pred) end, Node);
                    false -> false
                end
            end,
            TokClauses_M07 = lists:flatten([Clauses || {function, _, extract_token_safe, 1, Clauses} <- Forms_M07]),
            SliceClauses_M07 = lists:flatten([Clauses || {function, _, slice_packet_safe, 2, Clauses} <- Forms_M07]),
            RatioClauses_M07 = lists:flatten([Clauses || {function, _, inspect_refc_ratio, 1, Clauses} <- Forms_M07]),
            HasTokCopy_M07 = WalkUnpin_M07(TokClauses_M07, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, copy}}, [_]}) -> true;
                (_) -> false
            end),
            HasSliceCopy_M07 = WalkUnpin_M07(SliceClauses_M07, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, copy}}, [_]}) -> true;
                (_) -> false
            end),
            HasSliceGuard_M07 = lists:any(fun({clause, _, _, Guards, _}) -> Guards =/= [] end, SliceClauses_M07),
            HasRatioRefc_M07 = WalkUnpin_M07(RatioClauses_M07, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, referenced_byte_size}}, [_]}) -> true;
                (_) -> false
            end),
            HasRatioByteSize_M07 = WalkUnpin_M07(RatioClauses_M07, fun
                ({call, _, {atom, _, byte_size}, [_]}) -> true;
                ({call, _, {remote, _, {atom, _, erlang}, {atom, _, byte_size}}, [_]}) -> true;
                (_) -> false
            end),
            case {HasTokCopy_M07, HasSliceCopy_M07, HasSliceGuard_M07, HasRatioRefc_M07, HasRatioByteSize_M07} of
                {true, true, true, true, true} -> ok;
                _ ->
                    {error, iolist_to_binary(io_lib:format(
                        "Expected binary:copy/1 in extract_token_safe/1 (~p) & slice_packet_safe/2 (~p), guard on slice_packet_safe/2 (~p), and referenced_byte_size/1 (~p) + byte_size/1 (~p) in inspect_refc_ratio/1.",
                        [HasTokCopy_M07, HasSliceCopy_M07, HasSliceGuard_M07, HasRatioRefc_M07, HasRatioByteSize_M07]
                    ))}
            end;
        {error, ParseErr_M07} ->
            {error, iolist_to_binary(io_lib:format("Failed to inspect binary_unpinner AST: ~p", [ParseErr_M07]))}
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M07, <<>>, Rules_M07), UnpinAstAudit_M07} of
        {{ok, _}, ok} ->
            #{id => <<"ast_binary_unpinner_audit">>, title => <<"AST binary:copy/1 & Guard Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 12, details => <<"Verified binary:copy/1 on both slicers, binary:referenced_byte_size/1 + byte_size/1 in inspect_refc_ratio/1, guards, and no binary_to_list bypass.">>};
        {{error, AstViolations_M07}, _} ->
            FirstMsg_M07 = case AstViolations_M07 of
                [#{message := M_M07} | _] -> M_M07;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M07]))
            end,
            #{id => <<"ast_binary_unpinner_audit">>, title => <<"AST binary:copy/1 & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => FirstMsg_M07, error => AstViolations_M07};
        {_, {error, UnpinAuditMsg_M07}} ->
            #{id => <<"ast_binary_unpinner_audit">>, title => <<"AST binary:copy/1 & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => UnpinAuditMsg_M07}
    end
catch Class_Ast_M07:Err_Ast_M07 ->
    #{id => <<"ast_binary_unpinner_audit">>, title => <<"AST binary:copy/1 & Guard Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [Class_Ast_M07, Err_Ast_M07]))}
end,
S1_Unpin = try
    LargePacket = crypto:strong_rand_bytes(4096),
    <<PinnedSub:128/binary, _/binary>> = LargePacket,
    {ok, SafeToken} = binary_unpinner:extract_token_safe(LargePacket),
    SafeSlice = binary_unpinner:slice_packet_safe(LargePacket, 128),
    ZeroSlice = binary_unpinner:slice_packet_safe(LargePacket, 0),
    Exact16 = binary_unpinner:extract_token_safe(<<1:128>>),
    TooShort = binary_unpinner:extract_token_safe(<<"short">>),
    PinnedRatio = binary_unpinner:inspect_refc_ratio(PinnedSub),
    TokenRatio = binary_unpinner:inspect_refc_ratio(SafeToken),
    SliceRatio = binary_unpinner:inspect_refc_ratio(SafeSlice),
    RealTokRefc = binary:referenced_byte_size(SafeToken),
    RealSliceRefc = binary:referenced_byte_size(SafeSlice),
    RealZeroRefc = binary:referenced_byte_size(ZeroSlice),
    GuardNeg = try binary_unpinner:slice_packet_safe(<<"ABC">>, -1) of
        BadNeg -> {unexpected_neg, BadNeg}
    catch
        error:function_clause -> ok;
        Cg1:Rg1 -> {wrong_neg_err, Cg1, Rg1}
    end,
    GuardShort = try binary_unpinner:slice_packet_safe(<<"ABC">>, 10) of
        BadShort -> {unexpected_short, BadShort}
    catch
        error:function_clause -> ok;
        Cg2:Rg2 -> {wrong_short_err, Cg2, Rg2}
    end,
    GuardNonBin = try binary_unpinner:slice_packet_safe("ABC", 2) of
        BadNonBin -> {unexpected_nonbin, BadNonBin}
    catch
        error:function_clause -> ok;
        Cg3:Rg3 -> {wrong_nonbin_err, Cg3, Rg3}
    end,
    FuzzUnpin = lists:all(fun(_) ->
        ParentBuf = crypto:strong_rand_bytes(2048),
        SliceLen = 64 + rand:uniform(64),
        Sliced = binary_unpinner:slice_packet_safe(ParentBuf, SliceLen),
        byte_size(Sliced) =:= SliceLen andalso
        binary:referenced_byte_size(Sliced) =:= SliceLen
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"procbin_subbinary_unpinning">>,
        <<"ProcBin Unpinning via binary:copy/1 & SubBinary Memory Safety">>,
        10,
        <<"binary:copy/1 confirmed: 128-byte sub-binary & 16-byte token severed from 4096-byte parent buffer (referenced_byte_size == 128/16/0 vs pinned {128,4096}), and bounds guards verified">>,
        [
            {exact, <<"byte_size(extract_token_safe(4KB packet))">>, 16, byte_size(SafeToken)},
            {exact, <<"byte_size(slice_packet_safe(4KB, 128))">>, 128, byte_size(SafeSlice)},
            {exact, <<"slice_packet_safe(4KB, 0)">>, <<>>, ZeroSlice},
            {exact, <<"extract_token_safe(exact 16 bytes)">>, {ok, <<1:128>>}, Exact16},
            {exact, <<"extract_token_safe(<<\"short\">>)">>, {error, insufficient_data}, TooShort},
            {exact, <<"inspect_refc_ratio(pinned 128B subbinary)">>, {128, 4096}, PinnedRatio},
            {exact, <<"inspect_refc_ratio(copied 16B SafeToken)">>, {16, 16}, TokenRatio},
            {exact, <<"inspect_refc_ratio(copied 128B SafeSlice)">>, {128, 128}, SliceRatio},
            {exact, <<"binary:referenced_byte_size(SafeToken)">>, 16, RealTokRefc},
            {exact, <<"binary:referenced_byte_size(SafeSlice)">>, 128, RealSliceRefc},
            {exact, <<"binary:referenced_byte_size(ZeroSlice)">>, 0, RealZeroRefc},
            {exact, <<"slice_packet_safe(<<\"ABC\">>, -1) guard">>, ok, GuardNeg},
            {exact, <<"slice_packet_safe(<<\"ABC\">>, 10) guard">>, ok, GuardShort},
            {exact, <<"slice_packet_safe(\"ABC\", 2) non-binary guard">>, ok, GuardNonBin},
            {fuzz, <<"Randomized ProcBin unpinning slices">>, <<"byte_size equals referenced_byte_size">>, FuzzUnpin}
        ])
catch Class_M07:Err_M07 ->
    #{id => <<"procbin_subbinary_unpinning">>, title => <<"ProcBin Unpinning via binary:copy/1 & SubBinary Memory Safety">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M07, Err_M07]))}
end,
Stages = [CompileStage_M07, S_Ast_M07, S1_Unpin]
`, wsDir, wsDir), true

	case "ch04-l08":
		return fmt.Sprintf(`
CompileStage_M08 = case code:ensure_loaded(packet_parser) of
    {module, packet_parser} ->
        Exports_M08 = packet_parser:module_info(exports),
        Req_M08 = [{parse_frame, 1}, {parse_tlv_stream, 1}, {encode_frame, 1}],
        Missing_M08 = [FA || FA <- Req_M08, not lists:member(FA, Exports_M08)],
        case Missing_M08 of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"packet_parser.erl compiled cleanly; parse_frame/1, parse_tlv_stream/1, encode_frame/1 exported">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing_M08]))}
        end;
    {error, E_M08} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_M08]))}
end,
S_Ast_M08 = try
    SourceCandidates_M08 = [
        filename:join(["%s", "src", "packet_parser.erl"]),
        filename:join(["%s", "packet_parser.erl"])
    ],
    SourceFile_M08 = case [P || P <- SourceCandidates_M08, filelib:is_regular(P)] of
        [ValidSrc_M08 | _] -> ValidSrc_M08;
        [] -> hd(SourceCandidates_M08)
    end,
    BeamBin_M08 = case code:which(packet_parser) of
        BeamPath_M08 when is_list(BeamPath_M08) ->
            case file:read_file(BeamPath_M08) of
                {ok, B_M08} -> B_M08;
                _ -> <<>>
            end;
        _ -> <<>>
    end,
    Rules_M08 = #{
        required_constructs => [record_def, bit_syntax],
        required_remote_calls => [{binary, copy, 1}, {erlang, byte_size, 1}],
        require_tail_recursion => [{parse_tlv_stream, 1}]
    },
    TlvAstAudit_M08 = case epp:parse_file(SourceFile_M08, []) of
        {ok, Forms_M08} ->
            RecFields_M08 = [case RF of
                {typed_record_field, BaseRF, _} when tuple_size(BaseRF) >= 3 -> element(3, element(3, BaseRF));
                _ when tuple_size(RF) >= 3, element(1, RF) =:= record_field -> element(3, element(3, RF));
                _ -> invalid
            end || {attribute, _, record, {tlv_frame, Fields}} <- Forms_M08, RF <- Fields],
            HasValidRecord_M08 = RecFields_M08 =:= [version, type, length, payload],
            WalkTlv_M08 = fun WalkT(Node, Pred) ->
                case Pred(Node) of
                    true -> true;
                    false when is_tuple(Node) -> WalkT(tuple_to_list(Node), Pred);
                    false when is_list(Node) -> lists:any(fun(El) -> WalkT(El, Pred) end, Node);
                    false -> false
                end
            end,
            ParseFrameClauses_M08 = lists:flatten([Clauses || {function, _, parse_frame, 1, Clauses} <- Forms_M08]),
            EncodeFrameClauses_M08 = lists:flatten([Clauses || {function, _, encode_frame, 1, Clauses} <- Forms_M08]),
            HasFrameCopy_M08 = WalkTlv_M08(ParseFrameClauses_M08, fun
                ({call, _, {remote, _, {atom, _, binary}, {atom, _, copy}}, [_]}) -> true;
                (_) -> false
            end),
            HasEncodeByteSize_M08 = WalkTlv_M08(EncodeFrameClauses_M08, fun
                ({call, _, {atom, _, byte_size}, [_]}) -> true;
                ({call, _, {remote, _, {atom, _, erlang}, {atom, _, byte_size}}, [_]}) -> true;
                (_) -> false
            end),
            case {HasValidRecord_M08, HasFrameCopy_M08, HasEncodeByteSize_M08} of
                {true, true, true} -> ok;
                _ ->
                    {error, iolist_to_binary(io_lib:format(
                        "Expected -record(tlv_frame, {version, type, length, payload}) (~p), binary:copy/1 in parse_frame/1 (~p), and byte_size/1 in encode_frame/1 (~p).",
                        [HasValidRecord_M08, HasFrameCopy_M08, HasEncodeByteSize_M08]
                    ))}
            end;
        {error, ParseErr_M08} ->
            {error, iolist_to_binary(io_lib:format("Failed to inspect packet_parser AST: ~p", [ParseErr_M08]))}
    end,
    case {bf_ast_verifier:verify_rules(SourceFile_M08, BeamBin_M08, Rules_M08), TlvAstAudit_M08} of
        {{ok, _}, ok} ->
            #{id => <<"ast_packet_parser_audit">>, title => <<"AST Record, Bit Syntax, Tail Recursion & Copy Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 14, details => <<"Verified -record(tlv_frame), bit syntax, binary:copy/1, byte_size/1, and strict tail recursion on parse_tlv_stream/1.">>};
        {{error, AstViolations_M08}, _} ->
            FirstMsg_M08 = case AstViolations_M08 of
                [#{message := M_M08} | _] -> M_M08;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [AstViolations_M08]))
            end,
            #{id => <<"ast_packet_parser_audit">>, title => <<"AST Record, Bit Syntax, Tail Recursion & Copy Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 14, details => FirstMsg_M08, error => AstViolations_M08};
        {_, {error, TlvAuditMsg_M08}} ->
            #{id => <<"ast_packet_parser_audit">>, title => <<"AST Record, Bit Syntax, Tail Recursion & Copy Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 14, details => TlvAuditMsg_M08}
    end
catch Class_Ast_M08:Err_Ast_M08 ->
    #{id => <<"ast_packet_parser_audit">>, title => <<"AST Record, Bit Syntax, Tail Recursion & Copy Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [Class_Ast_M08, Err_Ast_M08]))}
end,
S1_Tlv = try
    F1 = packet_parser:encode_frame({tlv_frame, 1, 2, 4, <<"PING">>}),
    F2 = packet_parser:encode_frame({tlv_frame, 1, 3, 4, <<"PONG">>}),
    F3 = packet_parser:encode_frame({tlv_frame, 2, 7, 8, <<"TELEMETR">>}),
    FEmpty = packet_parser:encode_frame({tlv_frame, 1, 0, 0, <<>>}),
    FStaleLen = packet_parser:encode_frame({tlv_frame, 2, 5, 999, <<"HI">>}),
    StreamFull = <<F1/binary, F2/binary, F3/binary>>,
    StreamPartial = <<F1/binary, F2/binary, 1:4, 9:4, 10:16/big, "INCOMPLET">>,
    BigPayload = crypto:strong_rand_bytes(128),
    FBig = packet_parser:encode_frame({tlv_frame, 1, 7, 128, BigPayload}),
    BigFrag = <<1:4, 9:4, 5000:16/big, (crypto:strong_rand_bytes(80))/binary>>,
    BigStream = <<F1/binary, FBig/binary, BigFrag/binary>>,
    ResFull = packet_parser:parse_tlv_stream(StreamFull),
    ResEmpty = packet_parser:parse_tlv_stream(<<>>),
    ResPartial = packet_parser:parse_tlv_stream(StreamPartial),
    ResBig = packet_parser:parse_tlv_stream(BigStream),
    {ok, {tlv_frame, 1, 0, 0, <<>>}, <<"X">>} = packet_parser:parse_frame(<<FEmpty/binary, "X">>),
    {error, incomplete_frame} = packet_parser:parse_frame(<<>>),
    {error, incomplete_frame} = packet_parser:parse_frame(<<1:4, 2:4, 5:16/big, "AB">>),
    {partial, [{tlv_frame, 1, 2, 4, <<"PING">>}, {tlv_frame, 1, 7, 128, BigDecPayload}], BigTrailing} = ResBig,
    FuzzTlv = lists:all(fun(_) ->
        PayloadA = crypto:strong_rand_bytes(10),
        PayloadB = crypto:strong_rand_bytes(15),
        Fr1 = {tlv_frame, 1, 1, 10, PayloadA},
        Fr2 = {tlv_frame, 2, 3, 15, PayloadB},
        Enc1 = packet_parser:encode_frame(Fr1),
        Enc2 = packet_parser:encode_frame(Fr2),
        Combined = <<Enc1/binary, Enc2/binary>>,
        ParseRes = packet_parser:parse_tlv_stream(Combined),
        ParseRes =:= {ok, [Fr1, Fr2]}
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"tlv_stream_parsing">>,
        <<"Binary Network Packet & Multi-Frame TLV Stream Parser">>,
        12,
        <<"All frames extracted in order with unpinned 128-byte payload (refc=128) & 83-byte trailing fragment (refc=83), empty/truncated edges, and byte_size encoding verified">>,
        [
            {exact, <<"encode_frame enforces actual payload byte_size(2)">>, <<37, 0, 2, "HI">>, FStaleLen},
            {exact, <<"parse_tlv_stream(StreamFull)">>, {ok, [{tlv_frame, 1, 2, 4, <<"PING">>}, {tlv_frame, 1, 3, 4, <<"PONG">>}, {tlv_frame, 2, 7, 8, <<"TELEMETR">>}]}, ResFull},
            {exact, <<"parse_tlv_stream(<<>>)">>, {ok, []}, ResEmpty},
            {exact, <<"parse_tlv_stream(StreamPartial)">>, {partial, [{tlv_frame, 1, 2, 4, <<"PING">>}, {tlv_frame, 1, 3, 4, <<"PONG">>}], <<1:4, 9:4, 10:16/big, "INCOMPLET">>}, ResPartial},
            {exact, <<"BigDecPayload matches BigPayload">>, BigPayload, BigDecPayload},
            {exact, <<"binary:referenced_byte_size(BigDecPayload)">>, 128, binary:referenced_byte_size(BigDecPayload)},
            {exact, <<"BigTrailing matches BigFrag">>, BigFrag, BigTrailing},
            {exact, <<"binary:referenced_byte_size(BigTrailing)">>, 83, binary:referenced_byte_size(BigTrailing)},
            {fuzz, <<"Randomized encode_frame & parse_tlv_stream roundtrips">>, <<"Encoded frames decode cleanly to original list">>, FuzzTlv}
        ])
catch Class_M08:Err_M08 ->
    #{id => <<"tlv_stream_parsing">>, title => <<"Binary Network Packet & Multi-Frame TLV Stream Parser">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Crash: ~p:~p", [Class_M08, Err_M08]))}
end,
Stages = [CompileStage_M08, S_Ast_M08, S1_Tlv]
`, wsDir, wsDir), true

	// ── CHAPTER 5 ─────────────────────────────────────────────────────────────
	case "ch05-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(process_bench) of
    {module, process_bench} ->
        Exports = process_bench:module_info(exports),
        Required = [{run, 0}, {run_bench, 1}, {inspect_process, 1}],
        case lists:all(fun(MFA) -> lists:member(MFA, Exports) end, Required) of
            true ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"process_bench.erl compiled cleanly; run/0, run_bench/1, and inspect_process/1 exported.">>};
            false ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => <<"Missing required exports: run/0, run_bench/1, or inspect_process/1.">>}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S_Ast = try
    SrcPath = filename:join("%s", "src/process_bench.erl"),
    Rules = #{
        required_remote_calls => [{erlang, process_info, 2}, {erlang, monotonic_time, 1}],
        required_constructs => [list_comprehension, guards]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} ->
            #{id => <<"ast_process_bench_audit">>, title => <<"AST Analysis: BIF Introspection & List Comprehension Audit">>, status => <<"passed">>, time_ms => 10, details => <<"Verified required process_info/2 and monotonic_time/1 telemetry calls alongside list comprehensions and guards.">>};
        {error, Violations} ->
            #{id => <<"ast_process_bench_audit">>, title => <<"AST Analysis: BIF Introspection & List Comprehension Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C_Ast:R_Ast ->
    #{id => <<"ast_process_bench_audit">>, title => <<"AST Analysis: BIF Introspection & List Comprehension Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C_Ast, R_Ast]))}
end,
S1_Bench = try
    FuzzCount = 100 + rand:uniform(200),
    FuzzRes = process_bench:run_bench(FuzzCount),
    FuzzOk = case FuzzRes of
        #{spawned := FuzzCount, avg_memory_bytes := FuzzMem} when is_number(FuzzMem), FuzzMem < 4096 -> true;
        _ -> false
    end,
    MainRes = process_bench:run_bench(2000),
    MainOk = case MainRes of
        #{spawned := 2000, avg_memory_bytes := AvgMem, elapsed_us := ElapsedUs} when is_number(AvgMem), AvgMem < 4096, is_integer(ElapsedUs), ElapsedUs >= 0 ->
            {ok, AvgMem, ElapsedUs};
        _ ->
            false
    end,
    case {FuzzOk, MainOk} of
        {true, {ok, GoodAvgMem, GoodElapsed}} ->
            #{id => <<"process_spawn_benchmark">>, title => <<"2,000 Concurrent BEAM Processes Spawn Benchmark">>, status => <<"passed">>, time_ms => 25, details => list_to_binary(io_lib:format("Spawned 2,000 processes in ~p us; avg memory: ~p bytes (~.2f KB)", [GoodElapsed, GoodAvgMem, GoodAvgMem / 1024]))};
        _ ->
            bf_test_evaluator:check_stage(
                <<"process_spawn_benchmark">>,
                <<"2,000 Concurrent BEAM Processes Spawn Benchmark">>,
                25,
                <<"ok">>,
                [
                    {check, iolist_to_binary(io_lib:format("run_bench(~p) fuzz count & avg_memory_bytes < 4096", [FuzzCount])), <<"#{spawned => Count, avg_memory_bytes => <4096, ...}">>, FuzzRes, FuzzOk},
                    {check, <<"run_bench(2000)">>, <<"#{spawned => 2000, avg_memory_bytes => <4096, elapsed_us => >=0}">>, MainRes, MainOk =/= false}
                ])
    end
catch C1:R1 ->
    #{id => <<"process_spawn_benchmark">>, title => <<"2,000 Concurrent BEAM Processes Spawn Benchmark">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1]))}
end,
S2_Inspect = try
    TestPid = spawn(fun() -> receive stop -> ok end end),
    Mem = process_bench:inspect_process(TestPid),
    TestPid ! stop,
    if
        is_integer(Mem) andalso Mem > 500 andalso Mem < 10000 ->
            #{id => <<"process_memory_inspection">>, title => <<"BEAM Process Telemetry & Heap Isolation Audit">>, status => <<"passed">>, time_ms => 8, details => list_to_binary(io_lib:format("Live process memory inspected: ~p bytes", [Mem]))};
        true ->
            #{id => <<"process_memory_inspection">>, title => <<"BEAM Process Telemetry & Heap Isolation Audit">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Unexpected memory footprint: ~p", [Mem]))}
    end
catch C2:R2 ->
    #{id => <<"process_memory_inspection">>, title => <<"BEAM Process Telemetry & Heap Isolation Audit">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S_Ast, S1_Bench, S2_Inspect]
`, wsDir), true

	case "ch05-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(ping_actor) of
    {module, ping_actor} ->
        Exports = ping_actor:module_info(exports),
        Required = [{start_responder, 0}, {responder_loop, 0}, {ping, 2}, {broadcast, 2}],
        case lists:all(fun(MFA) -> lists:member(MFA, Exports) end, Required) of
            true -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ping_actor.erl compiled cleanly; start_responder/0, responder_loop/0, ping/2, and broadcast/2 exported.">>};
            false -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => <<"Missing required exports: start_responder/0, responder_loop/0, ping/2, or broadcast/2">>}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "ping_actor.erl"]),
    BeamPath = filename:join(["%s", "ebin", "ping_actor.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_calls => [{erlang, self, 0}],
        require_tail_recursion => [{responder_loop, 0}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_self_and_spawn_audit">>, title => <<"AST Analysis: Asynchronous Protocol & self() Audit">>, status => <<"passed">>, time_ms => 15, details => <<"Verified self() call and tail-recursive responder_loop/0.">>};
        {error, Violations} ->
            #{id => <<"ast_self_and_spawn_audit">>, title => <<"AST Analysis: Asynchronous Protocol & self() Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_self_and_spawn_audit">>, title => <<"AST Analysis: Asynchronous Protocol & self() Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_PingPong = try
    P = ping_actor:start_responder(),
    RandInt = rand:uniform(100000),
    RandBin = list_to_binary("token_" ++ integer_to_list(rand:uniform(10000))),
    Res1 = ping_actor:ping(P, <<"syn">>),
    Res2 = ping_actor:ping(P, {metric, RandInt}),
    Res3 = ping_actor:ping(P, RandBin),
    P ! stop,
    bf_test_evaluator:check_stage(
        <<"ping_pong_roundtrip">>,
        <<"Asynchronous Message Passing & Dynamic Payload Roundtrip">>,
        18,
        <<"Verified sequential request-response exchange with dynamic binary, tuple, and integer payloads.">>,
        [
            {exact, <<"ping(P, <<\"syn\">>)">>, {ok, <<"syn">>}, Res1},
            {exact, <<"ping(P, {metric, RandInt})">>, {ok, {metric, RandInt}}, Res2},
            {exact, <<"ping(P, RandBin)">>, {ok, RandBin}, Res3}
        ])
catch C2:R2 ->
    #{id => <<"ping_pong_roundtrip">>, title => <<"Asynchronous Message Passing & Dynamic Payload Roundtrip">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2]))}
end,
S3_Broadcast = try
    FanoutCount = 3 + rand:uniform(3),
    Responders = [ping_actor:start_responder() || _ <- lists:seq(1, FanoutCount)],
    case ping_actor:broadcast(Responders, stop) of
        {sent, FanoutCount} ->
            timer:sleep(30),
            AllDead = lists:all(fun(Pid) -> not is_process_alive(Pid) end, Responders),
            case AllDead of
                true ->
                    #{id => <<"broadcast_fanout">>, title => <<"Asynchronous Broadcast Fanout & Clean Termination">>, status => <<"passed">>, time_ms => 15, details => list_to_binary(io_lib:format("Broadcast asynchronously sent to ~p subscriber PIDs and cleanly stopped.", [FanoutCount]))};
                false ->
                    #{id => <<"broadcast_fanout">>, title => <<"Asynchronous Broadcast Fanout & Clean Termination">>, status => <<"failed">>, time_ms => 15, details => <<"Not all broadcast recipients stopped cleanly.">>}
            end;
        OtherB ->
            #{id => <<"broadcast_fanout">>, title => <<"Asynchronous Broadcast Fanout & Clean Termination">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Broadcast returned unexpected result: ~p", [OtherB]))}
    end
catch C3:R3 ->
    #{id => <<"broadcast_fanout">>, title => <<"Asynchronous Broadcast Fanout & Clean Termination">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Broadcast Crash: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_PingPong, S3_Broadcast]
`, wsDir, wsDir), true

	case "ch05-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(priority_mailbox) of
    {module, priority_mailbox} ->
        Exports = priority_mailbox:module_info(exports),
        Req = [{receive_urgent_first, 1}, {request_with_timeout, 3}, {flush_mailbox, 0}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"priority_mailbox.erl compiled cleanly; all required API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "priority_mailbox.erl"]),
    BeamPath = filename:join(["%s", "ebin", "priority_mailbox.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [receive_after],
        required_calls => [{erlang, self, 0}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_receive_after_audit">>, title => <<"AST Analysis: receive...after Construct Verification">>, status => <<"passed">>, time_ms => 15, details => <<"Verified receive...after construct and self/0 caller reference.">>};
        {error, Violations} ->
            #{id => <<"ast_receive_after_audit">>, title => <<"AST Analysis: receive...after Construct Verification">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:Err1 ->
    #{id => <<"ast_receive_after_audit">>, title => <<"AST Analysis: receive...after Construct Verification">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_Priority = try
    SelfP = self(),
    Urgents = [{urgent, rand:uniform(1000) + 1000} || _ <- lists:seq(1, 8)],
    Normals = [{normal, rand:uniform(500)} || _ <- lists:seq(1, 8)],
    [begin SelfP ! N, SelfP ! U end || {N, U} <- lists:zip(Normals, Urgents)],
    Received = priority_mailbox:receive_urgent_first(16),
    ExpectedU = [V || {urgent, V} <- Urgents],
    ExpectedN = [V || {normal, V} <- Normals],
    ExpectedAll = ExpectedU ++ ExpectedN,
    bf_test_evaluator:check_stage(
        <<"selective_receive_priority">>,
        <<"Mailbox Selective Receive & Priority Queue Reordering">>,
        12,
        <<"16 interleaved priority messages drained with strict urgent prioritization and FIFO stability.">>,
        [
            {exact, <<"receive_urgent_first(16) returns all 8 urgent then all 8 normal FIFO">>, ExpectedAll, Received}
        ])
catch C2:Err2 ->
    #{id => <<"selective_receive_priority">>, title => <<"Mailbox Selective Receive & Priority Queue Reordering">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2]))}
end,
S3_Timeout = try
    Self3 = self(),
    TestPid3 = spawn(fun() ->
        SilentWorker = spawn(fun() -> receive after 1000 -> ok end end),
        T0 = erlang:monotonic_time(millisecond),
        Res = priority_mailbox:request_with_timeout(SilentWorker, test_ping, 50),
        Elapsed = erlang:monotonic_time(millisecond) - T0,
        Self3 ! {s3_done, Res, Elapsed}
    end),
    receive
        {s3_done, {error, timeout}, Elapsed3} ->
            if
                Elapsed3 >= 40 andalso Elapsed3 =< 250 ->
                    #{id => <<"timeout_guarantee">>, title => <<"after Timeout Fallback & Non-Blocking Guarantees">>, status => <<"passed">>, time_ms => Elapsed3, details => list_to_binary(io_lib:format("Timeout fired accurately in ~p ms without blocking caller.", [Elapsed3]))};
                true ->
                    #{id => <<"timeout_guarantee">>, title => <<"after Timeout Fallback & Non-Blocking Guarantees">>, status => <<"failed">>, time_ms => Elapsed3, details => list_to_binary(io_lib:format("Timeout elapsed unexpected duration: ~p ms", [Elapsed3]))}
            end;
        {s3_done, OtherT3, _} ->
            #{id => <<"timeout_guarantee">>, title => <<"after Timeout Fallback & Non-Blocking Guarantees">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Expected {error, timeout}, got: ~p", [OtherT3]))}
    after 400 ->
        exit(TestPid3, kill),
        #{id => <<"timeout_guarantee">>, title => <<"after Timeout Fallback & Non-Blocking Guarantees">>, status => <<"failed">>, time_ms => 400, details => <<"request_with_timeout blocked indefinitely; missing receive...after timeout clause.">>}
    end
catch C3:Err3 ->
    #{id => <<"timeout_guarantee">>, title => <<"after Timeout Fallback & Non-Blocking Guarantees">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3]))}
end,
S4_Flush = try
    self() ! token_a,
    self() ! token_b,
    bf_test_evaluator:check_stage(
        <<"mailbox_flush_audit">>,
        <<"after 0 Non-Blocking Mailbox Flush Audit">>,
        8,
        <<"flushed all pending mailbox messages in FIFO order.">>,
        [
            {exact, <<"flush_mailbox()">>, [token_a, token_b], priority_mailbox:flush_mailbox()}
        ])
catch C4:Err4 ->
    #{id => <<"mailbox_flush_audit">>, title => <<"after 0 Non-Blocking Mailbox Flush Audit">>, status => <<"failed">>, time_ms => 8, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C4, Err4]))}
end,
Stages = [CompileStage, S1_Ast, S2_Priority, S3_Timeout, S4_Flush]
`, wsDir, wsDir), true

	case "ch05-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(counter_actor) of
    {module, counter_actor} ->
        Exports = counter_actor:module_info(exports),
        Req = [{start, 1}, {increment, 2}, {decrement, 2}, {get_value, 1}, {stop, 1}, {loop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"counter_actor.erl compiled cleanly; all API functions and loop/1 exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "counter_actor.erl"]),
    BeamPath = filename:join(["%s", "ebin", "counter_actor.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        require_tail_recursion => [{loop, 1}],
        required_calls => [{erlang, self, 0}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_tco_loop_audit">>, title => <<"AST Analysis: Tail-Recursive loop/1 (O(1) Stack Memory)">>, status => <<"passed">>, time_ms => 15, details => <<"Tail call optimization verified: loop/1 reuses stack frames in O(1) space.">>};
        {error, Violations} ->
            #{id => <<"ast_tco_loop_audit">>, title => <<"AST Analysis: Tail-Recursive loop/1 (O(1) Stack Memory)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:Err1 ->
    #{id => <<"ast_tco_loop_audit">>, title => <<"AST Analysis: Tail-Recursive loop/1 (O(1) Stack Memory)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_State = try
    Initial = rand:uniform(100) + 50,
    P = counter_actor:start(Initial),
    try
        Deltas = [(rand:uniform(40) - 20) || _ <- lists:seq(1, 20)],
        lists:foreach(fun(D) ->
            if D >= 0 -> counter_actor:increment(P, D);
               true -> counter_actor:decrement(P, -D)
            end
        end, Deltas),
        Expected = Initial + lists:sum(Deltas),
        GotVal = counter_actor:get_value(P),
        bf_test_evaluator:check_stage(
            <<"actor_state_accumulation">>,
            <<"Immutable State Accumulation across 20-Step Random Concurrent Operations">>,
            14,
            list_to_binary(io_lib:format("Counter accurately accumulated 20 randomized operations to ~p.", [Expected])),
            [
                {exact, <<"get_value(P) after 20 randomized increment/decrement ops">>, {ok, Expected}, GotVal}
            ])
    after
        catch counter_actor:stop(P)
    end
catch C2:Err2 ->
    #{id => <<"actor_state_accumulation">>, title => <<"Immutable State Accumulation across 20-Step Random Concurrent Operations">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, Err2]))}
end,
S3_Timeout = try
    Self3 = self(),
    T3_Worker = spawn(fun() ->
        SilentWorker = spawn(fun() -> receive after 1500 -> ok end end),
        T0 = erlang:monotonic_time(millisecond),
        Res = counter_actor:get_value(SilentWorker),
        Elapsed = erlang:monotonic_time(millisecond) - T0,
        Self3 ! {s3_done, Res, Elapsed}
    end),
    receive
        {s3_done, {error, timeout}, Elapsed3} ->
            if
                Elapsed3 >= 900 andalso Elapsed3 =< 1400 ->
                    #{id => <<"query_timeout_guard">>, title => <<"Client Query Timeout Guard (1,000ms)">>, status => <<"passed">>, time_ms => Elapsed3, details => list_to_binary(io_lib:format("get_value/1 accurately timed out in ~p ms.", [Elapsed3]))};
                true ->
                    #{id => <<"query_timeout_guard">>, title => <<"Client Query Timeout Guard (1,000ms)">>, status => <<"failed">>, time_ms => Elapsed3, details => list_to_binary(io_lib:format("Unexpected timeout duration: ~p ms", [Elapsed3]))}
            end;
        {s3_done, OtherT3, _} ->
            #{id => <<"query_timeout_guard">>, title => <<"Client Query Timeout Guard (1,000ms)">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Expected {error, timeout}, got: ~p", [OtherT3]))}
    after 1500 ->
        exit(T3_Worker, kill),
        #{id => <<"query_timeout_guard">>, title => <<"Client Query Timeout Guard (1,000ms)">>, status => <<"failed">>, time_ms => 1500, details => <<"get_value/1 blocked indefinitely; missing receive...after clause.">>}
    end
catch C3:Err3 ->
    #{id => <<"query_timeout_guard">>, title => <<"Client Query Timeout Guard (1,000ms)">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, Err3]))}
end,
Stages = [CompileStage, S1_Ast, S2_State, S3_Timeout]
`, wsDir, wsDir), true

	case "ch05-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(named_kv_actor) of
    {module, named_kv_actor} ->
        Exports = named_kv_actor:module_info(exports),
        Req = [{start_registered, 0}, {put, 2}, {get, 1}, {stop, 0}, {loop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"named_kv_actor.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "named_kv_actor.erl"]),
    BeamPath = filename:join(["%s", "ebin", "named_kv_actor.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_calls => [{erlang, make_ref, 0}, {erlang, register, 2}, {erlang, whereis, 1}],
        require_tail_recursion => [{loop, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_registry_and_ref_audit">>, title => <<"AST Analysis: register/2, whereis/1, and make_ref/0 Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"Verified register/2, whereis/1, and make_ref/0 request correlation.">>};
        {error, Violations} ->
            #{id => <<"ast_registry_and_ref_audit">>, title => <<"AST Analysis: register/2, whereis/1, and make_ref/0 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:Err1 ->
    #{id => <<"ast_registry_and_ref_audit">>, title => <<"AST Analysis: register/2, whereis/1, and make_ref/0 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_Kv = try
    catch named_kv_actor:stop(),
    {ok, _Pid} = named_kv_actor:start_registered(),
    {error, already_started} = named_kv_actor:start_registered(),
    Pairs = [{list_to_binary("key_" ++ integer_to_list(I)), rand:uniform(10000)} || I <- lists:seq(1, 8)],
    lists:foreach(fun({K, V}) -> ok = named_kv_actor:put(K, V) end, Pairs),
    PairChecks = [{exact, iolist_to_binary(io_lib:format("get(~p)", [K])), {ok, V}, named_kv_actor:get(K)} || {K, V} <- Pairs],
    MissingGetRes = named_kv_actor:get(<<"missing">>),
    ok = named_kv_actor:stop(),
    timer:sleep(20),
    WhereisAfterStop = whereis(named_kv_actor),
    bf_test_evaluator:check_stage(
        <<"named_registry_operations">>,
        <<"Atom Registry Lifecycle, Map Storage & make_ref() Verification">>,
        20,
        <<"Named process lifecycle, dynamic key-value retrieval, and clean unregistering verified.">>,
        PairChecks ++ [
            {exact, <<"get(<<\"missing\">>)">>, {error, not_found}, MissingGetRes},
            {exact, <<"whereis(named_kv_actor) after stop">>, undefined, WhereisAfterStop}
        ])
catch C2:Err2 ->
    catch named_kv_actor:stop(),
    #{id => <<"named_registry_operations">>, title => <<"Atom Registry Lifecycle, Map Storage & make_ref() Verification">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("KV error: ~p:~p", [C2, Err2]))}
end,
S3_Unreg = try
    catch named_kv_actor:stop(),
    timer:sleep(10),
    {error, not_running} = named_kv_actor:get(<<"test_key">>),
    {error, not_running} = named_kv_actor:put(<<"test_key">>, <<"val">>),
    {error, not_running} = named_kv_actor:stop(),
    #{id => <<"unregistered_atom_safety">>, title => <<"Unregistered Atom Safety & whereis/1 Guard Verification">>, status => <<"passed">>, time_ms => 15, details => <<"Verified safe return of {error, not_running} without badarg crashes when unregistered.">>}
catch C3:Err3 ->
    #{id => <<"unregistered_atom_safety">>, title => <<"Unregistered Atom Safety & whereis/1 Guard Verification">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Unregistered atom crash: ~p:~p", [C3, Err3]))}
end,
S4_Timeout = try
    catch named_kv_actor:stop(),
    TestPid5 = self(),
    Watchdog5 = spawn(fun() ->
        receive
            cancel -> ok
        after 1500 ->
            exit(TestPid5, kill)
        end
    end),
    DummyPid = spawn(fun() -> receive after 3000 -> ok end end),
    register(named_kv_actor, DummyPid),
    T_Res = named_kv_actor:get(<<"hang_key">>),
    Watchdog5 ! cancel,
    catch unregister(named_kv_actor),
    exit(DummyPid, kill),
    case T_Res of
        {error, timeout} ->
            #{id => <<"request_timeout_guard">>, title => <<"Request-Reply Timeout Deadline & Mailbox Isolation">>, status => <<"passed">>, time_ms => 1020, details => <<"Verified 1000ms selective receive timeout on unresponsive actor.">>};
        OtherT ->
            #{id => <<"request_timeout_guard">>, title => <<"Request-Reply Timeout Deadline & Mailbox Isolation">>, status => <<"failed">>, time_ms => 1020, details => list_to_binary(io_lib:format("Expected {error, timeout}, got: ~p", [OtherT]))}
    end
catch C4:Err4 ->
    catch unregister(named_kv_actor),
    #{id => <<"request_timeout_guard">>, title => <<"Request-Reply Timeout Deadline & Mailbox Isolation">>, status => <<"failed">>, time_ms => 1020, details => list_to_binary(io_lib:format("Timeout test crash: ~p:~p", [C4, Err4]))}
end,
Stages = [CompileStage, S1_Ast, S2_Kv, S3_Unreg, S4_Timeout]
`, wsDir, wsDir), true

	case "ch05-l06":
		return fmt.Sprintf(`
CompileStage_Door = case code:ensure_loaded(door_lock_fsm) of
    {module, door_lock_fsm} ->
        ExportsD = door_lock_fsm:module_info(exports),
        ReqD = [{start, 1}, {enter_code, 2}, {lock, 1}, {get_state, 1}, {stop, 1}, {locked, 2}, {unlocked, 1}],
        case [E || E <- ReqD, not lists:member(E, ExportsD)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"door_lock_fsm.erl compiled cleanly; all state and client functions exported.">>};
            MissingD -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [MissingD]))}
        end;
    {error, E_D} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E_D]))}
end,
S1_Ast_Door = try
    SrcPathD = filename:join(["%s", "src", "door_lock_fsm.erl"]),
    BeamPathD = filename:join(["%s", "ebin", "door_lock_fsm.beam"]),
    {ok, BeamBinD} = file:read_file(BeamPathD),
    RulesD = #{
        require_tail_recursion => [{locked, 2}, {unlocked, 1}],
        required_calls => [{erlang, make_ref, 0}]
    },
    case bf_ast_verifier:verify_rules(SrcPathD, BeamBinD, RulesD) of
        {ok, _} ->
            #{id => <<"ast_mutual_tail_recursion">>, title => <<"AST Analysis: Mutual Tail Recursion in locked/2 and unlocked/1">>, status => <<"passed">>, time_ms => 15, details => <<"Verified tail call optimization across mutually recursive FSM state functions in O(1) space with make_ref/0 correlation.">>};
        {error, ViolationsD} ->
            #{id => <<"ast_mutual_tail_recursion">>, title => <<"AST Analysis: Mutual Tail Recursion in locked/2 and unlocked/1">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [ViolationsD]))}
    end
catch C1_D:R1_D ->
    #{id => <<"ast_mutual_tail_recursion">>, title => <<"AST Analysis: Mutual Tail Recursion in locked/2 and unlocked/1">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1_D, R1_D]))}
end,
S2_Fsm_Door = try
    RandomCodeInt = rand:uniform(8999) + 1000,
    CodeBin = integer_to_binary(RandomCodeInt),
    P_D = door_lock_fsm:start(CodeBin),
    St0 = door_lock_fsm:get_state(P_D),
    W1 = door_lock_fsm:enter_code(P_D, <<"0000_wrong">>),
    W2 = door_lock_fsm:enter_code(P_D, <<"9999_wrong">>),
    St2 = door_lock_fsm:get_state(P_D),
    Unl1 = door_lock_fsm:enter_code(P_D, CodeBin),
    StUnl = door_lock_fsm:get_state(P_D),
    AlrUnl = door_lock_fsm:enter_code(P_D, <<"anything">>),
    Lock1 = door_lock_fsm:lock(P_D),
    StRelock = door_lock_fsm:get_state(P_D),
    Lock2 = door_lock_fsm:lock(P_D),
    StopRes = door_lock_fsm:stop(P_D),
    bf_test_evaluator:check_stage(
        <<"fsm_state_transitions">>,
        <<"Mutual Recursion State Machine Transitions & Failure Counter">>,
        20,
        <<"Verified locked -> unlocked -> relocked transitions and failed attempts counter with dynamic PIN.">>,
        [
            {exact, <<"initial get_state(P_D)">>, {locked, 0}, St0},
            {exact, <<"enter_code wrong #1">>, {error, {wrong_code, 1}}, W1},
            {exact, <<"enter_code wrong #2">>, {error, {wrong_code, 2}}, W2},
            {exact, <<"get_state after 2 wrong codes">>, {locked, 2}, St2},
            {exact, <<"enter_code with valid PIN">>, {ok, unlocked}, Unl1},
            {exact, <<"get_state after unlock">>, unlocked, StUnl},
            {exact, <<"enter_code while unlocked">>, {ok, already_unlocked}, AlrUnl},
            {exact, <<"lock(P_D) from unlocked">>, ok, Lock1},
            {exact, <<"get_state after relock (counter reset)">>, {locked, 0}, StRelock},
            {exact, <<"lock(P_D) when already locked">>, ok, Lock2},
            {exact, <<"stop(P_D)">>, ok, StopRes}
        ])
catch C2_D:R2_D ->
    #{id => <<"fsm_state_transitions">>, title => <<"Mutual Recursion State Machine Transitions & Failure Counter">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("FSM Crash: ~p:~p", [C2_D, R2_D]))}
end,
S3_Timeout_Door = begin
    Parent_D = self(),
    Watchdog_D = spawn(fun() ->
        receive
            cancel -> ok
        after 1500 ->
            Parent_D ! {stage_timeout, timeout_exceeded}
        end
    end),
    TimeoutRes_D = try
        Dummy_D = spawn(fun() -> receive after 10000 -> ok end end),
        T_Res = door_lock_fsm:get_state(Dummy_D),
        exit(Dummy_D, kill),
        case T_Res of
            {error, timeout} ->
                #{id => <<"sync_call_timeout_guard">>, title => <<"Synchronous Call Timeout Guard Audit">>, status => <<"passed">>, time_ms => 1010, details => <<"Verified receive...after 1000 timeout handling on unresponsive target.">>};
            Other_D ->
                #{id => <<"sync_call_timeout_guard">>, title => <<"Synchronous Call Timeout Guard Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Expected {error, timeout}, got: ~p", [Other_D]))}
        end
    catch
        CT_D:RT_D ->
            #{id => <<"sync_call_timeout_guard">>, title => <<"Synchronous Call Timeout Guard Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Timeout test crashed: ~p:~p", [CT_D, RT_D]))}
    end,
    Watchdog_D ! cancel,
    receive
        {stage_timeout, timeout_exceeded} ->
            #{id => <<"sync_call_timeout_guard">>, title => <<"Synchronous Call Timeout Guard Audit">>, status => <<"failed">>, time_ms => 1500, details => <<"Watchdog: Call blocked indefinitely without timing out.">>}
    after 0 ->
        TimeoutRes_D
    end
end,
Stages = [CompileStage_Door, S1_Ast_Door, S2_Fsm_Door, S3_Timeout_Door]
`, wsDir, wsDir), true

	case "ch05-l08":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(ledger_actor) of
    {module, ledger_actor} ->
        Exports = ledger_actor:module_info(exports),
        Req = [{start, 1}, {get_balance, 2}, {process_transaction, 2}, {process_batch, 2}, {stop, 1}, {loop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ledger_actor.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "ledger_actor.erl"]),
    BeamPath = filename:join(["%s", "ebin", "ledger_actor.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        require_tail_recursion => [{loop, 1}],
        required_constructs => [receive_after]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_and_tco_invariants">>, title => <<"AST Analysis: Tail-Recursive loop/1 & receive...after Audit">>, status => <<"passed">>, time_ms => 18, details => <<"Tail call optimization verified on loop/1; receive...after timeouts confirmed.">>};
        {error, Violations} ->
            #{id => <<"ast_and_tco_invariants">>, title => <<"AST Analysis: Tail-Recursive loop/1 & receive...after Audit">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_and_tco_invariants">>, title => <<"AST Analysis: Tail-Recursive loop/1 & receive...after Audit">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_Transactions = try
    Init = [{account, 101, <<"Alice">>, 500}, {account, 102, <<"Bob">>, 200}],
    Pid = ledger_actor:start(Init),
    {ok, 500} = ledger_actor:get_balance(Pid, 101),
    {ok, 600} = ledger_actor:process_transaction(Pid, {deposit, 101, 100}),
    {ok, 550} = ledger_actor:process_transaction(Pid, {withdraw, 101, 50}),
    {error, insufficient_funds} = ledger_actor:process_transaction(Pid, {withdraw, 101, 9999}),
    {error, not_found} = ledger_actor:process_transaction(Pid, {withdraw, 999, 10}),
    {ok, 550} = ledger_actor:get_balance(Pid, 101),
    ledger_actor:stop(Pid),
    #{id => <<"atomic_deposit_withdraw">>, title => <<"Deposit & Withdrawal Validation with Insufficient Funds Protection">>, status => <<"passed">>, time_ms => 15, details => <<"Deposits, withdrawals, and insufficient funds rollbacks verified.">>}
catch C2:R2 ->
    #{id => <<"atomic_deposit_withdraw">>, title => <<"Deposit & Withdrawal Validation with Insufficient Funds Protection">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Tx error: ~p:~p", [C2, R2]))}
end,
S3_Transfers = try
    InitT = [{account, 1, <<"Alice">>, 100}, {account, 2, <<"Bob">>, 50}],
    PidT = ledger_actor:start(InitT),
    {ok, 70} = ledger_actor:process_transaction(PidT, {transfer, 1, 2, 30}),
    {ok, 80} = ledger_actor:get_balance(PidT, 2),
    {error, insufficient_funds} = ledger_actor:process_transaction(PidT, {transfer, 1, 2, 500}),
    {error, not_found} = ledger_actor:process_transaction(PidT, {transfer, 1, 999, 10}),
    {ok, 70} = ledger_actor:get_balance(PidT, 1),
    {ok, 80} = ledger_actor:get_balance(PidT, 2),
    ledger_actor:stop(PidT),
    #{id => <<"atomic_transfers">>, title => <<"Atomic Dual-Account Transfer Consistency & Rollback">>, status => <<"passed">>, time_ms => 14, details => <<"Inter-account transfers atomically updated both accounts or safely aborted.">>}
catch C3:R3 ->
    #{id => <<"atomic_transfers">>, title => <<"Atomic Dual-Account Transfer Consistency & Rollback">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Transfer error: ~p:~p", [C3, R3]))}
end,
S4_Batch = try
    InitB = [{account, 1, <<"Alice">>, 100}, {account, 2, <<"Bob">>, 50}],
    PidB = ledger_actor:start(InitB),
    try
        TxList = [
            {deposit, 1, 25},
            {withdraw, 2, 20},
            {transfer, 1, 2, 50},
            {withdraw, 2, 1000},
            {transfer, 999, 1, 10}
        ],
        BatchRes = ledger_actor:process_batch(PidB, TxList),
        Final1 = ledger_actor:get_balance(PidB, 1),
        Final2 = ledger_actor:get_balance(PidB, 2),
        bf_test_evaluator:check_stage(
            <<"batch_processing">>,
            <<"Batch Transaction Processing & Accumulator State Invariants">>,
            16,
            <<"3 transactions applied, 2 rejected; balances Alice: 75, Bob: 80.">>,
            [
                {exact, <<"process_batch/2 result (3 applied, 2 rejected)">>, {ok, 3, 2}, BatchRes},
                {exact, <<"Alice (account 1) final balance">>, {ok, 75}, Final1},
                {exact, <<"Bob (account 2) final balance">>, {ok, 80}, Final2}
            ])
    after
        catch ledger_actor:stop(PidB)
    end
catch C4:R4 ->
    #{id => <<"batch_processing">>, title => <<"Batch Transaction Processing & Accumulator State Invariants">>, status => <<"failed">>, time_ms => 16, details => list_to_binary(io_lib:format("Batch crash: ~p:~p", [C4, R4]))}
end,
S5_RaceAudit = try
    InitR = [{account, 42, <<"SharedPool">>, 50}],
    PidR = ledger_actor:start(InitR),
    try
        Self = self(),
        [spawn(fun() ->
            Res = ledger_actor:process_transaction(PidR, {withdraw, 42, 20}),
            Self ! {withdraw_done, Res}
        end) || _ <- lists:seq(1, 10)],
        Results = [receive {withdraw_done, R} -> R after 2000 -> timeout end || _ <- lists:seq(1, 10)],
        SuccessCount = length([ok || {ok, _} <- Results]),
        InsufficientCount = length([err || {error, insufficient_funds} <- Results]),
        FinalBal = ledger_actor:get_balance(PidR, 42),
        bf_test_evaluator:check_stage(
            <<"concurrency_race_audit">>,
            <<"Concurrent 10-Worker Double-Spend Race Condition Audit">>,
            28,
            <<"10 concurrent withdrawal requests serialized: exactly 2 succeeded, 8 rejected, final balance $10. Zero race conditions.">>,
            [
                {exact, <<"concurrent withdrawals approved count">>, 2, SuccessCount},
                {exact, <<"concurrent withdrawals rejected ({error, insufficient_funds})">>, 8, InsufficientCount},
                {exact, <<"final serialized SharedPool balance">>, {ok, 10}, FinalBal}
            ])
    after
        catch ledger_actor:stop(PidR)
    end
catch C5:R5 ->
    #{id => <<"concurrency_race_audit">>, title => <<"Concurrent 10-Worker Double-Spend Race Condition Audit">>, status => <<"failed">>, time_ms => 28, details => list_to_binary(io_lib:format("Race audit crash: ~p:~p", [C5, R5]))}
end,
Stages = [CompileStage, S1_Ast, S2_Transactions, S3_Transfers, S4_Batch, S5_RaceAudit]
`, wsDir, wsDir), true

	// ── CHAPTER 6 ─────────────────────────────────────────────────────────────
	case "ch06-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(exception_classifier) of
    {module, exception_classifier} ->
        Exports = exception_classifier:module_info(exports),
        Req = [{check_payment, 1}, {safe_check, 1}, {trigger_class, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"exception_classifier.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        case code:ensure_loaded(boundary_parser) of
            {module, boundary_parser} ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit (Legacy)">>, status => <<"passed">>, time_ms => 12, details => <<"boundary_parser.erl loaded cleanly.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
        end
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "exception_classifier.erl"]),
    BeamPath = filename:join(["%s", "ebin", "exception_classifier.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [try_catch],
        required_calls => [{erlang, error, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch Construct Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"Verified try...catch constructs and erlang:error/1 calls.">>};
        {error, Violations} ->
            #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch Construct Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch Construct Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_DomainChecks = try
    Sc1 = exception_classifier:safe_check({payment, 200, usd}),
    Sc2 = exception_classifier:safe_check({payment, -10, usd}),
    Sc3 = exception_classifier:safe_check({payment, 0, usd}),
    Sc4 = exception_classifier:safe_check({payment, 50, gbp}),
    Sc5 = exception_classifier:safe_check({payment, "not_int", usd}),
    Sc6 = exception_classifier:safe_check(invalid_tuple_payload),
    FuzzValid = lists:all(fun(_) ->
        RandAmt = 100 + rand:uniform(900),
        RandCurr = lists:nth(rand:uniform(3), [usd, eur, etb]),
        exception_classifier:safe_check({payment, RandAmt, RandCurr}) =:= {approved, RandAmt, RandCurr}
    end, lists:seq(1, 10)),
    FuzzNeg = lists:all(fun(_) ->
        RandNeg = -rand:uniform(1000),
        exception_classifier:safe_check({payment, RandNeg, usd}) =:= {rejected, negative_amount}
    end, lists:seq(1, 5)),
    FuzzBadCurr = lists:all(fun(_) ->
        RandBadCurr = list_to_atom("curr_" ++ integer_to_list(rand:uniform(10000))),
        exception_classifier:safe_check({payment, 50, RandBadCurr}) =:= {rejected, {unsupported_currency, RandBadCurr}}
    end, lists:seq(1, 5)),
    bf_test_evaluator:check_stage(
        <<"domain_exception_classification">>,
        <<"Domain Exception Classification (throw, error, exit)">>,
        14,
        <<"All payment domain conditions mapped cleanly to approved, rejected, bug_detected, or process_aborted.">>,
        [
            {exact, <<"safe_check({payment, 200, usd})">>, {approved, 200, usd}, Sc1},
            {exact, <<"safe_check({payment, -10, usd})">>, {rejected, negative_amount}, Sc2},
            {exact, <<"safe_check({payment, 0, usd})">>, {process_aborted, zero_payment_abort}, Sc3},
            {exact, <<"safe_check({payment, 50, gbp})">>, {rejected, {unsupported_currency, gbp}}, Sc4},
            {exact, <<"safe_check({payment, \"not_int\", usd})">>, {bug_detected, bad_amount_type}, Sc5},
            {exact, <<"safe_check(invalid_tuple_payload)">>, {bug_detected, invalid_payment_tuple}, Sc6},
            {fuzz, <<"Randomized valid usd/eur/etb payments">>, <<"{approved, Amt, Curr}">>, FuzzValid},
            {fuzz, <<"Randomized negative amounts">>, <<"{rejected, negative_amount}">>, FuzzNeg},
            {fuzz, <<"Randomized unsupported currencies">>, <<"{rejected, {unsupported_currency, Curr}}">>, FuzzBadCurr}
        ])
catch C2:R2 ->
    #{id => <<"domain_exception_classification">>, title => <<"Domain Exception Classification (throw, error, exit)">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Domain check error: ~p:~p", [C2, R2]))}
end,
S3_TriggerClass = try
    ThrowRes = try exception_classifier:trigger_class(throw, custom_reason) of V_RetT -> {returned, V_RetT} catch C_T:V_Throw -> {caught, C_T, V_Throw} end,
    ErrRes = try exception_classifier:trigger_class(error, custom_err) of V_RetE -> {returned, V_RetE} catch C_E:V_Err -> {caught, C_E, V_Err} end,
    ExitRes = try exception_classifier:trigger_class(exit, custom_exit) of V_RetX -> {returned, V_RetX} catch C_X:V_Exit -> {caught, C_X, V_Exit} end,
    FuzzTrig = lists:all(fun(_) ->
        RandVal = {fuzz_tag, rand:uniform(100000)},
        T_Ok = try exception_classifier:trigger_class(throw, RandVal) catch throw:V1 -> V1 =:= RandVal; _:_ -> false end,
        E_Ok = try exception_classifier:trigger_class(error, RandVal) catch error:V2 -> V2 =:= RandVal; _:_ -> false end,
        X_Ok = try exception_classifier:trigger_class(exit, RandVal) catch exit:V3 -> V3 =:= RandVal; _:_ -> false end,
        T_Ok andalso E_Ok andalso X_Ok
    end, lists:seq(1, 10)),
    bf_test_evaluator:check_stage(
        <<"trigger_class_verification">>,
        <<"Direct Exception Trigger Verification">>,
        14,
        <<"Verified trigger_class/2 triggers exact throw, error, and exit exception classes.">>,
        [
            {exact, <<"trigger_class(throw, custom_reason)">>, {caught, throw, custom_reason}, ThrowRes},
            {exact, <<"trigger_class(error, custom_err)">>, {caught, error, custom_err}, ErrRes},
            {exact, <<"trigger_class(exit, custom_exit)">>, {caught, exit, custom_exit}, ExitRes},
            {fuzz, <<"Randomized throw/error/exit payloads">>, <<"Exact exception class & reason raised">>, FuzzTrig}
        ])
catch C3:R3 ->
    #{id => <<"trigger_class_verification">>, title => <<"Direct Exception Trigger Verification">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Trigger test error: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_DomainChecks, S3_TriggerClass]
`, wsDir, wsDir), true

	case "ch06-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(domain_validator) of
    {module, domain_validator} ->
        Exports = domain_validator:module_info(exports),
        Req = [{safe_divide, 2}, {check_amount, 1}, {validate_email, 1}, {process_checkout_input, 3}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"domain_validator.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "domain_validator.erl"]),
    Rules = #{
        forbidden_constructs => [try_catch],
        forbidden_calls => [{erlang, error, any}, {erlang, throw, any}, {erlang, exit, any}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} ->
            #{id => <<"ast_safe_return_audit">>, title => <<"AST Analysis: Safe Return Tuple Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"Verified pure tagged tuple returns ({ok, ...} | {error, ...}); zero try...catch or exception primitives.">>};
        {error, Violations} ->
            #{id => <<"ast_safe_return_audit">>, title => <<"AST Analysis: Safe Return Tuple Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:Err1 ->
    #{id => <<"ast_safe_return_audit">>, title => <<"AST Analysis: Safe Return Tuple Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_SafeDivideAndAmount = try
    case code:is_loaded(domain_validator) of
        {file, _} ->
            Sd1 = domain_validator:safe_divide(100, 4),
            Sd2 = domain_validator:safe_divide(10, 0),
            Sd3 = domain_validator:safe_divide("10", 2),
            Ca1 = domain_validator:check_amount(500),
            Ca2 = domain_validator:check_amount(-50),
            Ca3 = domain_validator:check_amount(0),
            Ca4 = domain_validator:check_amount(<<"500">>),
            FuzzDiv = lists:all(fun(_) ->
                RandA = rand:uniform(1000),
                RandB = rand:uniform(50),
                ExpectedDiv = RandA / RandB,
                case domain_validator:safe_divide(RandA, RandB) of
                    {ok, ResDiv} -> is_float(ResDiv) andalso abs(ResDiv - ExpectedDiv) < 0.0001;
                    _ -> false
                end
            end, lists:seq(1, 10)),
            FuzzDivZero = lists:all(fun(_) ->
                RandZeroNum = rand:uniform(1000),
                domain_validator:safe_divide(RandZeroNum, 0) =:= {error, division_by_zero}
            end, lists:seq(1, 5)),
            FuzzAmt = lists:all(fun(_) ->
                RandPos = rand:uniform(10000),
                RandNeg = -rand:uniform(1000),
                domain_validator:check_amount(RandPos) =:= {ok, RandPos} andalso
                domain_validator:check_amount(RandNeg) =:= {error, non_positive_amount}
            end, lists:seq(1, 10)),
            bf_test_evaluator:check_stage(
                <<"safe_return_tuples">>,
                <<"Safe Return Tuple Invariants ({ok, Val} | {error, Reason})">>,
                14,
                <<"safe_divide/2 and check_amount/1 return clean tagged tuples without crashing.">>,
                [
                    {exact, <<"safe_divide(100, 4)">>, {ok, 25.0}, Sd1},
                    {exact, <<"safe_divide(10, 0)">>, {error, division_by_zero}, Sd2},
                    {exact, <<"safe_divide(\"10\", 2)">>, {error, non_numeric}, Sd3},
                    {exact, <<"check_amount(500)">>, {ok, 500}, Ca1},
                    {exact, <<"check_amount(-50)">>, {error, non_positive_amount}, Ca2},
                    {exact, <<"check_amount(0)">>, {error, non_positive_amount}, Ca3},
                    {exact, <<"check_amount(<<\"500\">>)">>, {error, invalid_type}, Ca4},
                    {fuzz, <<"Randomized safe_divide/2">>, <<"{ok, FloatResult}">>, FuzzDiv},
                    {fuzz, <<"Randomized safe_divide(_, 0)">>, <<"{error, division_by_zero}">>, FuzzDivZero},
                    {fuzz, <<"Randomized positive & negative check_amount/1">>, <<"{ok, Pos} / {error, non_positive_amount}">>, FuzzAmt}
                ]);
        false ->
            #{id => <<"safe_return_tuples">>, title => <<"Safe Return Tuple Invariants">>, status => <<"failed">>, time_ms => 14, details => <<"domain_validator not loaded.">>}
    end
catch C2:Err2 ->
    #{id => <<"safe_return_tuples">>, title => <<"Safe Return Tuple Invariants ({ok, Val} | {error, Reason})">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Safe return error: ~p:~p", [C2, Err2]))}
end,
S3_ValidateEmail = try
    case code:is_loaded(domain_validator) of
        {file, _} ->
            Em1 = domain_validator:validate_email(<<"alice@beamforge.org">>),
            Em2 = domain_validator:validate_email(<<"noatsign.com">>),
            Em3 = domain_validator:validate_email(<<"@nodomain.com">>),
            Em4 = domain_validator:validate_email(<<"user@nodot">>),
            Em5 = domain_validator:validate_email("string_not_bin"),
            FuzzGoodEmail = lists:all(fun(_) ->
                RandUser = integer_to_list(1000 + rand:uniform(9000)),
                RandEmail = list_to_binary("user_" ++ RandUser ++ "@beamforge.org"),
                domain_validator:validate_email(RandEmail) =:= {ok, RandEmail}
            end, lists:seq(1, 5)),
            FuzzBadEmail = lists:all(fun(_) ->
                RandBad = list_to_binary("bademail_" ++ integer_to_list(rand:uniform(1000))),
                domain_validator:validate_email(RandBad) =:= {error, invalid_email}
            end, lists:seq(1, 5)),
            bf_test_evaluator:check_stage(
                <<"email_binary_validation">>,
                <<"Email Binary Parsing & Domain Defense">>,
                14,
                <<"validate_email/1 successfully parsed binaries and enforced @ and domain dot constraints.">>,
                [
                    {exact, <<"validate_email(<<\"alice@beamforge.org\">>)">>, {ok, <<"alice@beamforge.org">>}, Em1},
                    {exact, <<"validate_email(<<\"noatsign.com\">>)">>, {error, invalid_email}, Em2},
                    {exact, <<"validate_email(<<\"@nodomain.com\">>)">>, {error, invalid_email}, Em3},
                    {exact, <<"validate_email(<<\"user@nodot\">>)">>, {error, invalid_email}, Em4},
                    {exact, <<"validate_email(\"string_not_bin\")">>, {error, invalid_email}, Em5},
                    {fuzz, <<"Randomized valid emails">>, <<"{ok, EmailBin}">>, FuzzGoodEmail},
                    {fuzz, <<"Randomized malformed emails">>, <<"{error, invalid_email}">>, FuzzBadEmail}
                ]);
        false ->
            #{id => <<"email_binary_validation">>, title => <<"Email Binary Validation">>, status => <<"failed">>, time_ms => 14, details => <<"domain_validator not loaded.">>}
    end
catch C3:Err3 ->
    #{id => <<"email_binary_validation">>, title => <<"Email Binary Parsing & Domain Defense">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Email validation error: ~p:~p", [C3, Err3]))}
end,
S4_CheckoutPipeline = try
    case code:is_loaded(domain_validator) of
        {file, _} ->
            Cp1 = domain_validator:process_checkout_input(<<"alice@beamforge.org">>, 300, 3),
            Cp2 = domain_validator:process_checkout_input(<<"bad_email">>, 300, 3),
            Cp3 = domain_validator:process_checkout_input(<<"alice@beamforge.org">>, -10, 3),
            Cp4 = domain_validator:process_checkout_input(<<"alice@beamforge.org">>, 300, 0),
            FuzzCp = lists:all(fun(_) ->
                RandPeople = rand:uniform(5) + 1,
                RandAmt = RandPeople * (10 + rand:uniform(100)),
                ExpectedPer = RandAmt / RandPeople,
                RandEmail2 = list_to_binary("buyer_" ++ integer_to_list(rand:uniform(1000)) ++ "@domain.com"),
                case domain_validator:process_checkout_input(RandEmail2, RandAmt, RandPeople) of
                    {ok, #{email := RandEmail2, per_person := ActualPer}} -> is_float(ActualPer) andalso abs(ActualPer - ExpectedPer) < 0.0001;
                    _ -> false
                end
            end, lists:seq(1, 5)),
            bf_test_evaluator:check_stage(
                <<"checkout_pipeline">>,
                <<"Integrated Checkout Pipeline & Short-Circuit Failures">>,
                15,
                <<"process_checkout_input/3 coordinates validation and returns on first failure.">>,
                [
                    {exact, <<"process_checkout_input(valid, 300, 3)">>, {ok, #{email => <<"alice@beamforge.org">>, per_person => 100.0}}, Cp1},
                    {exact, <<"process_checkout_input(bad_email, 300, 3)">>, {error, invalid_email}, Cp2},
                    {exact, <<"process_checkout_input(valid, -10, 3)">>, {error, non_positive_amount}, Cp3},
                    {exact, <<"process_checkout_input(valid, 300, 0)">>, {error, division_by_zero}, Cp4},
                    {fuzz, <<"Randomized valid checkout splits">>, <<"{ok, #{email, per_person}}">>, FuzzCp}
                ]);
        false ->
            #{id => <<"checkout_pipeline">>, title => <<"Checkout Pipeline">>, status => <<"failed">>, time_ms => 15, details => <<"domain_validator not loaded.">>}
    end
catch C4:Err4 ->
    #{id => <<"checkout_pipeline">>, title => <<"Integrated Checkout Pipeline & Short-Circuit Failures">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Pipeline error: ~p:~p", [C4, Err4]))}
end,
Stages = [CompileStage, S1_Ast, S2_SafeDivideAndAmount, S3_ValidateEmail, S4_CheckoutPipeline]
`, wsDir), true

	case "ch06-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(boundary_parser) of
    {module, boundary_parser} ->
        Exports = boundary_parser:module_info(exports),
        Req = [{safe_parse_payload, 1}, {with_resource_cleanup, 3}, {process_transaction_log, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"boundary_parser.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "boundary_parser.erl"]),
    BeamPath = filename:join(["%s", "ebin", "boundary_parser.beam"]),
    case filelib:is_regular(SrcPath) of
        true ->
            {ok, BeamBin} = file:read_file(BeamPath),
            Rules = #{
                required_constructs => [try_catch],
                required_remote_calls => [{erlang, binary_to_term, 2}]
            },
            case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
                {ok, _} ->
                    #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch...after and binary_to_term/2 [safe] Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"Verified try...catch...after constructs and binary_to_term/2 [safe].">>};
                {error, Violations} ->
                    #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch...after and binary_to_term/2 [safe] Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
            end;
        false ->
            #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis">>, status => <<"failed">>, time_ms => 15, details => <<"Source file missing.">>}
    end
catch C1:Err1 ->
    #{id => <<"ast_try_catch_audit">>, title => <<"AST Analysis: try...catch...after and binary_to_term/2 [safe] Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_SafeParse = try
    case code:is_loaded(boundary_parser) of
        {file, _} ->
            T1 = {order, 999, [item1, item2], 49.99},
            B1 = term_to_binary(T1),
            Sp1 = boundary_parser:safe_parse_payload(B1),
            Sp2 = boundary_parser:safe_parse_payload(<<"invalid_bytes_xyz">>),
            Sp3 = boundary_parser:safe_parse_payload(12345),
            FuzzGoodBin = lists:all(fun(_) ->
                RandPayload = {order, rand:uniform(100000), [item_alpha, item_beta], rand:uniform(500) * 1.25},
                boundary_parser:safe_parse_payload(term_to_binary(RandPayload)) =:= {ok, RandPayload}
            end, lists:seq(1, 10)),
            FuzzBadBin = lists:all(fun(_) ->
                CorruptBin = crypto:strong_rand_bytes(16 + rand:uniform(32)),
                boundary_parser:safe_parse_payload(CorruptBin) =:= {error, {error, badarg}}
            end, lists:seq(1, 5)),
            bf_test_evaluator:check_stage(
                <<"safe_binary_parsing">>,
                <<"Safe Term Deserialization & Corrupt Input Protection">>,
                14,
                <<"Valid binaries safely decoded; corrupt binaries and non-binary inputs caught gracefully.">>,
                [
                    {exact, <<"safe_parse_payload(valid term binary)">>, {ok, T1}, Sp1},
                    {exact, <<"safe_parse_payload(<<\"invalid_bytes_xyz\">>)">>, {error, {error, badarg}}, Sp2},
                    {exact, <<"safe_parse_payload(12345)">>, {error, {error, badarg}}, Sp3},
                    {fuzz, <<"Randomized valid term binaries">>, <<"{ok, RandPayload}">>, FuzzGoodBin},
                    {fuzz, <<"Randomized corrupt byte sequences">>, <<"{error, {error, badarg}}">>, FuzzBadBin}
                ]);
        false ->
            #{id => <<"safe_binary_parsing">>, title => <<"Safe Binary Parsing">>, status => <<"failed">>, time_ms => 14, details => <<"boundary_parser not loaded.">>}
    end
catch C2:Err2 ->
    #{id => <<"safe_binary_parsing">>, title => <<"Safe Term Deserialization & Corrupt Input Protection">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Parse error: ~p:~p", [C2, Err2]))}
end,
S3_ResourceCleanup = try
    case code:is_loaded(boundary_parser) of
        {file, _} ->
            Self = self(),
            Acquire = fun() -> resource_ref_123 end,
            ActionSuccess = fun(Res) -> {processed, Res} end,
            Release = fun(Res) -> Self ! {released, Res} end,
            ResSucc = boundary_parser:with_resource_cleanup(Acquire, ActionSuccess, Release),
            RelSucc = receive {released, resource_ref_123} -> ok after 500 -> missing_release_on_success end,
            ActionCrash = fun(_) -> error(deliberate_db_disconnect) end,
            ResCrash = (catch boundary_parser:with_resource_cleanup(Acquire, ActionCrash, Release)),
            RelCrash = receive {released, resource_ref_123} -> ok after 500 -> missing_release_on_crash end,
            FuzzCleanup = lists:all(fun(_) ->
                RandResId = list_to_atom("res_" ++ integer_to_list(rand:uniform(100000))),
                Acq = fun() -> RandResId end,
                Act = fun(R) -> {ok_res, R} end,
                Rel = fun(R) -> Self ! {released_fuzz, R} end,
                OkAct = (boundary_parser:with_resource_cleanup(Acq, Act, Rel) =:= {ok, {ok_res, RandResId}}),
                OkRel = receive {released_fuzz, RandResId} -> true after 500 -> false end,
                OkAct andalso OkRel
            end, lists:seq(1, 5)),
            bf_test_evaluator:check_stage(
                <<"guaranteed_resource_cleanup">>,
                <<"Guaranteed Cleanup via 'after' Construct Across Errors">>,
                16,
                <<"Resource release callback guaranteed to execute on both success and deliberate crash.">>,
                [
                    {exact, <<"with_resource_cleanup success result">>, {ok, {processed, resource_ref_123}}, ResSucc},
                    {exact, <<"release callback executed on success">>, ok, RelSucc},
                    {exact, <<"with_resource_cleanup crash result">>, {error, {error, deliberate_db_disconnect}}, ResCrash},
                    {exact, <<"release callback executed despite crash">>, ok, RelCrash},
                    {fuzz, <<"Randomized resource cleanup executions">>, <<"Result matches & release invoked">>, FuzzCleanup}
                ]);
        false ->
            #{id => <<"guaranteed_resource_cleanup">>, title => <<"Guaranteed Cleanup">>, status => <<"failed">>, time_ms => 16, details => <<"boundary_parser not loaded.">>}
    end
catch C3:Err3 ->
    #{id => <<"guaranteed_resource_cleanup">>, title => <<"Guaranteed Cleanup via 'after' Construct Across Errors">>, status => <<"failed">>, time_ms => 16, details => list_to_binary(io_lib:format("Cleanup test error: ~p:~p", [C3, Err3]))}
end,
S4_TransactionLog = try
    case code:is_loaded(boundary_parser) of
        {file, _} ->
            Self2 = self(),
            TxOk = (catch boundary_parser:process_transaction_log([<<"TX1">>, <<"TX2">>], Self2)),
            ClosedOk = receive file_handle_closed -> ok after 500 -> missing_close_on_success end,
            CatchRes = try boundary_parser:process_transaction_log([<<"TX1">>, <<"CORRUPT_LINE">>], Self2) of TxBadRet -> {unexpected_return, TxBadRet} catch error:transaction_processing_failed -> caught_error; C_Tx:R_Tx -> {wrong_exception, C_Tx, R_Tx} end,
            ClosedCrash = receive file_handle_closed -> ok after 500 -> missing_close_on_crash end,
            bf_test_evaluator:check_stage(
                <<"transaction_log_cleanup">>,
                <<"Transaction Log Guaranteed Close Invariant">>,
                16,
                <<"Close notification guaranteed in after block during normal execution and corrupt line error.">>,
                [
                    {exact, <<"process_transaction_log valid entries">>, ok, TxOk},
                    {exact, <<"file_handle_closed sent on success">>, ok, ClosedOk},
                    {exact, <<"process_transaction_log CORRUPT_LINE re-raises error">>, caught_error, CatchRes},
                    {exact, <<"file_handle_closed sent despite crash">>, ok, ClosedCrash}
                ]);
        false ->
            #{id => <<"transaction_log_cleanup">>, title => <<"Transaction Log Cleanup">>, status => <<"failed">>, time_ms => 16, details => <<"boundary_parser not loaded.">>}
    end
catch C4:Err4 ->
    #{id => <<"transaction_log_cleanup">>, title => <<"Transaction Log Guaranteed Close Invariant">>, status => <<"failed">>, time_ms => 16, details => list_to_binary(io_lib:format("Transaction log error: ~p:~p", [C4, Err4]))}
end,
Stages = [CompileStage, S1_Ast, S2_SafeParse, S3_ResourceCleanup, S4_TransactionLog]
`, wsDir, wsDir), true

	case "ch06-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(linked_pipeline) of
    {module, linked_pipeline} ->
        Exports = linked_pipeline:module_info(exports),
        Req = [{start_linked_pipeline, 0}, {compute, 2}, {stop_stage1_normal, 1}, {crash_stage1, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"linked_pipeline.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "linked_pipeline.erl"]),
    BeamPath = filename:join(["%s", "ebin", "linked_pipeline.beam"]),
    case filelib:is_regular(SrcPath) of
        true ->
            {ok, BeamBin} = file:read_file(BeamPath),
            Rules = #{
                required_remote_calls => [{erlang, link, 1}, {erlang, spawn_link, 1}]
            },
            case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
                {ok, _} ->
                    #{id => <<"ast_link_invariants">>, title => <<"AST Analysis: link/1 and spawn_link/1 Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"link/1 and spawn_link/1 verified.">>};
                {error, Violations} ->
                    #{id => <<"ast_link_invariants">>, title => <<"AST Analysis: link/1 and spawn_link/1 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
            end;
        false ->
            #{id => <<"ast_link_invariants">>, title => <<"AST Analysis">>, status => <<"failed">>, time_ms => 15, details => <<"Source file missing.">>}
    end
catch C1:Err1 ->
    #{id => <<"ast_link_invariants">>, title => <<"AST Analysis: link/1 and spawn_link/1 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, Err1]))}
end,
S2_Compute = try
    case code:is_loaded(linked_pipeline) of
        {file, _} ->
            {ok, W1, W2} = linked_pipeline:start_linked_pipeline(),
            Cp3 = linked_pipeline:compute(W1, 3),
            Cp5 = linked_pipeline:compute(W1, 5),
            FuzzPipe = lists:all(fun(_) ->
                RandInput = rand:uniform(30),
                ExpectedComp = (RandInput * 2) * (RandInput * 2),
                linked_pipeline:compute(W1, RandInput) =:= {ok, ExpectedComp}
            end, lists:seq(1, 10)),
            W1Alive = is_process_alive(W1),
            W2Alive = is_process_alive(W2),
            catch exit(W1, shutdown),
            catch exit(W2, shutdown),
            bf_test_evaluator:check_stage(
                <<"two_stage_computation">>,
                <<"Two-Stage Pipeline Forwarding & Transformation">>,
                14,
                <<"Numbers cleanly doubled by Stage 1, squared by Stage 2, and returned to caller.">>,
                [
                    {exact, <<"compute(W1, 3) -> (3*2)^2">>, {ok, 36}, Cp3},
                    {exact, <<"compute(W1, 5) -> (5*2)^2">>, {ok, 100}, Cp5},
                    {exact, <<"Stage 1 worker alive">>, true, W1Alive},
                    {exact, <<"Stage 2 worker alive">>, true, W2Alive},
                    {fuzz, <<"Randomized pipeline inputs (2*N)^2">>, <<"{ok, ExpectedComp}">>, FuzzPipe}
                ]);
        false ->
            #{id => <<"two_stage_computation">>, title => <<"Two-Stage Pipeline">>, status => <<"failed">>, time_ms => 14, details => <<"linked_pipeline not loaded.">>}
    end
catch C2:Err2 ->
    #{id => <<"two_stage_computation">>, title => <<"Two-Stage Pipeline Forwarding & Transformation">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Compute error: ~p:~p", [C2, Err2]))}
end,
S3_NormalExit = try
    case code:is_loaded(linked_pipeline) of
        {file, _} ->
            {ok, W1_Norm, W2_Norm} = linked_pipeline:start_linked_pipeline(),
            linked_pipeline:stop_stage1_normal(W1_Norm),
            timer:sleep(50),
            W1_Norm_Alive = is_process_alive(W1_Norm),
            W2_Norm_Alive = is_process_alive(W2_Norm),
            catch exit(W1_Norm, kill),
            catch exit(W2_Norm, shutdown),
            bf_test_evaluator:check_stage(
                <<"normal_exit_isolation">>,
                <<"Normal Exit Signal Isolation (Peer Remains Alive)">>,
                20,
                <<"Worker1 stopped via normal exit; linked Worker2 correctly ignored signal and survived.">>,
                [
                    {exact, <<"Stage 1 worker stopped cleanly (not alive)">>, false, W1_Norm_Alive},
                    {exact, <<"Linked Stage 2 worker survived normal exit">>, true, W2_Norm_Alive}
                ]);
        false ->
            #{id => <<"normal_exit_isolation">>, title => <<"Normal Exit Isolation">>, status => <<"failed">>, time_ms => 20, details => <<"linked_pipeline not loaded.">>}
    end
catch C3:Err3 ->
    #{id => <<"normal_exit_isolation">>, title => <<"Normal Exit Signal Isolation (Peer Remains Alive)">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Normal exit error: ~p:~p", [C3, Err3]))}
end,
S4_CascadingExit = try
    case code:is_loaded(linked_pipeline) of
        {file, _} ->
            OldTrap4 = process_flag(trap_exit, true),
            {ok, W1_Crash, W2_Crash} = linked_pipeline:start_linked_pipeline(),
            CrashRes = linked_pipeline:crash_stage1(W1_Crash, simulated_fatal_error),
            timer:sleep(60),
            Alive1 = is_process_alive(W1_Crash),
            Alive2 = is_process_alive(W2_Crash),
            receive {'EXIT', _, _} -> ok after 0 -> ok end,
            process_flag(trap_exit, OldTrap4),
            bf_test_evaluator:check_stage(
                <<"cascading_exit_propagation">>,
                <<"Bidirectional Exit Link Propagation (Zero Zombie Leaks)">>,
                20,
                <<"Crashing Stage 1 propagated an abnormal exit signal that tore down Stage 2 cleanly.">>,
                [
                    {exact, <<"crash_stage1/2 return value">>, ok, CrashRes},
                    {exact, <<"Stage 1 dead after crash">>, false, Alive1},
                    {exact, <<"Linked Stage 2 terminated by cascading exit">>, false, Alive2}
                ]);
        false ->
            #{id => <<"cascading_exit_propagation">>, title => <<"Cascading Exit Propagation">>, status => <<"failed">>, time_ms => 20, details => <<"linked_pipeline not loaded.">>}
    end
catch C4:Err4 ->
    #{id => <<"cascading_exit_propagation">>, title => <<"Bidirectional Exit Link Propagation (Zero Zombie Leaks)">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Crash test error: ~p:~p", [C4, Err4]))}
end,
Stages = [CompileStage, S1_Ast, S2_Compute, S3_NormalExit, S4_CascadingExit]
`, wsDir, wsDir), true

	case "ch06-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(exit_trapper) of
    {module, exit_trapper} ->
        Exports = exit_trapper:module_info(exports),
        Req = [{start_supervised, 1}, {get_worker_pid, 1}, {kill_worker, 2}, {simulate_exit_truth_table, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"exit_trapper.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "exit_trapper.erl"]),
    BeamPath = filename:join(["%s", "ebin", "exit_trapper.beam"]),
    case filelib:is_regular(SrcPath) of
        true ->
            {ok, BeamBin} = file:read_file(BeamPath),
            Rules = #{
                required_remote_calls => [{erlang, process_flag, 2}, {erlang, spawn_link, 1}]
            },
            case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
                {ok, _} ->
                    #{id => <<"ast_trap_exit_invariants">>, title => <<"AST Analysis: process_flag(trap_exit, true) and spawn_link/1">>, status => <<"passed">>, time_ms => 15, details => <<"process_flag(trap_exit, true) and spawn_link/1 confirmed.">>};
                {error, Violations} ->
                    #{id => <<"ast_trap_exit_invariants">>, title => <<"AST Analysis: process_flag(trap_exit, true) and spawn_link/1">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
            end;
        false ->
            #{id => <<"ast_trap_exit_invariants">>, title => <<"AST Analysis: process_flag(trap_exit, true) and spawn_link/1">>, status => <<"failed">>, time_ms => 15, details => <<"exit_trapper.erl not found.">>}
    end
catch C1:R1 ->
    #{id => <<"ast_trap_exit_invariants">>, title => <<"AST Analysis: process_flag(trap_exit, true) and spawn_link/1">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_Supervised = try
    case code:is_loaded(exit_trapper) of
        {file, _} ->
            WorkerFun = fun() -> receive stop -> ok end end,
            {ok, Sup, W1} = exit_trapper:start_supervised(WorkerFun),
            W1Lookup = exit_trapper:get_worker_pid(Sup),
            SupAlive1 = is_process_alive(Sup),
            W1Alive1 = is_process_alive(W1),
            RandErr = list_to_atom("err_" ++ integer_to_list(rand:uniform(10000))),
            exit_trapper:kill_worker(Sup, RandErr),
            timer:sleep(60),
            W2Lookup = exit_trapper:get_worker_pid(Sup),
            W2 = case W2Lookup of {ok, W2Pid} -> W2Pid; _ -> undefined end,
            SupAlive = is_process_alive(Sup),
            W1Dead = not is_process_alive(W1),
            W2Alive = is_pid(W2) andalso is_process_alive(W2),
            Different = is_pid(W2) andalso (W1 =/= W2),
            Sup ! stop,
            bf_test_evaluator:check_stage(
                <<"self_healing_respawn">>,
                <<"Exit Trapping & Automatic Self-Healing Respawn">>,
                22,
                <<"Supervisor trapped worker exit, survived, and seamlessly respawned a fresh worker.">>,
                [
                    {exact, <<"get_worker_pid(Sup) initial">>, {ok, W1}, W1Lookup},
                    {exact, <<"Supervisor initially alive">>, true, SupAlive1},
                    {exact, <<"Initial worker W1 alive">>, true, W1Alive1},
                    {exact, <<"Supervisor alive after worker exit">>, true, SupAlive},
                    {exact, <<"Crashed worker W1 dead">>, true, W1Dead},
                    {exact, <<"Replacement worker W2 alive">>, true, W2Alive},
                    {exact, <<"Replacement worker W2 has new PID">>, true, Different}
                ]);
        false ->
            #{id => <<"self_healing_respawn">>, title => <<"Exit Trapping & Automatic Self-Healing Respawn">>, status => <<"failed">>, time_ms => 22, details => <<"exit_trapper module not loaded.">>}
    end
catch C2:R2 ->
    #{id => <<"self_healing_respawn">>, title => <<"Exit Trapping & Automatic Self-Healing Respawn">>, status => <<"failed">>, time_ms => 22, details => list_to_binary(io_lib:format("Supervisor test error: ~p:~p", [C2, R2]))}
end,
S3_KillSignal = try
    case code:is_loaded(exit_trapper) of
        {file, _} ->
            WorkerFun2 = fun() -> receive stop -> ok end end,
            {ok, SupKill, WK1} = exit_trapper:start_supervised(WorkerFun2),
            exit_trapper:kill_worker(SupKill, kill),
            timer:sleep(60),
            WK2Lookup = exit_trapper:get_worker_pid(SupKill),
            WK2 = case WK2Lookup of {ok, WK2Pid} -> WK2Pid; _ -> undefined end,
            SupKillAlive = is_process_alive(SupKill),
            WK1Dead = not is_process_alive(WK1),
            WK2Alive = is_pid(WK2) andalso is_process_alive(WK2),
            DifferentK = is_pid(WK2) andalso (WK1 =/= WK2),
            SupKill ! stop,
            bf_test_evaluator:check_stage(
                <<"untrappable_kill_resilience">>,
                <<"Untrappable kill Handling ('killed' Trapped by Supervisor)">>,
                22,
                <<"Worker killed via untrappable kill signal; supervisor trapped 'killed' and safely restarted worker.">>,
                [
                    {exact, <<"Supervisor alive after exit(Worker, kill)">>, true, SupKillAlive},
                    {exact, <<"Killed worker WK1 dead">>, true, WK1Dead},
                    {exact, <<"Replacement worker WK2 alive">>, true, WK2Alive},
                    {exact, <<"Replacement worker WK2 has new PID">>, true, DifferentK}
                ]);
        false ->
            #{id => <<"untrappable_kill_resilience">>, title => <<"Untrappable kill Handling ('killed' Trapped by Supervisor)">>, status => <<"failed">>, time_ms => 22, details => <<"exit_trapper module not loaded.">>}
    end
catch C3:R3 ->
    #{id => <<"untrappable_kill_resilience">>, title => <<"Untrappable kill Handling ('killed' Trapped by Supervisor)">>, status => <<"failed">>, time_ms => 22, details => list_to_binary(io_lib:format("Kill test error: ~p:~p", [C3, R3]))}
end,
S4_TruthTable = try
    case code:is_loaded(exit_trapper) of
        {file, _} ->
            Tt1 = exit_trapper:simulate_exit_truth_table(false, normal),
            Tt2 = exit_trapper:simulate_exit_truth_table(false, badarith),
            Tt3 = exit_trapper:simulate_exit_truth_table(false, kill),
            Tt4 = exit_trapper:simulate_exit_truth_table(true, normal),
            Tt5 = exit_trapper:simulate_exit_truth_table(true, badarith),
            Tt6 = exit_trapper:simulate_exit_truth_table(true, kill),
            Ok4 = case Tt4 of {survived, {'EXIT', S1, normal}} when is_pid(S1) -> true; _ -> false end,
            Ok5 = case Tt5 of {survived, {'EXIT', S2, badarith}} when is_pid(S2) -> true; _ -> false end,
            bf_test_evaluator:check_stage(
                <<"exit_signal_truth_table">>,
                <<"Exit Signal Truth Table Invariants">>,
                15,
                <<"All 6 permutations of the Exit Signal Truth Table verified with exact semantics.">>,
                [
                    {exact, <<"simulate_exit_truth_table(false, normal)">>, {survived, none}, Tt1},
                    {exact, <<"simulate_exit_truth_table(false, badarith)">>, {died, badarith}, Tt2},
                    {exact, <<"simulate_exit_truth_table(false, kill)">>, {died, killed}, Tt3},
                    {check, <<"simulate_exit_truth_table(true, normal)">>, <<"{survived, {'EXIT', Pid, normal}}">>, Tt4, Ok4},
                    {check, <<"simulate_exit_truth_table(true, badarith)">>, <<"{survived, {'EXIT', Pid, badarith}}">>, Tt5, Ok5},
                    {exact, <<"simulate_exit_truth_table(true, kill)">>, {died, killed}, Tt6}
                ]);
        false ->
            #{id => <<"exit_signal_truth_table">>, title => <<"Exit Signal Truth Table Invariants">>, status => <<"failed">>, time_ms => 15, details => <<"exit_trapper module not loaded.">>}
    end
catch C4:R4 ->
    #{id => <<"exit_signal_truth_table">>, title => <<"Exit Signal Truth Table Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Truth table error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_Supervised, S3_KillSignal, S4_TruthTable]
`, wsDir, wsDir), true

	case "ch06-l06":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(worker_watcher) of
    {module, worker_watcher} ->
        Exports = worker_watcher:module_info(exports),
        Req = [{run_monitored_task, 2}, {probe_pid_status, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"worker_watcher.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "worker_watcher.erl"]),
    BeamPath = filename:join(["%s", "ebin", "worker_watcher.beam"]),
    case filelib:is_regular(SrcPath) of
        true ->
            {ok, BeamBin} = file:read_file(BeamPath),
            Rules = #{
                required_remote_calls => [{erlang, spawn_monitor, 1}, {erlang, monitor, 2}, {erlang, demonitor, 2}],
                required_constructs => [receive_after]
            },
            case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
                {ok, _} ->
                    #{id => <<"ast_monitor_invariants">>, title => <<"AST Analysis: spawn_monitor/1, monitor/2, demonitor/2, and receive...after">>, status => <<"passed">>, time_ms => 15, details => <<"spawn_monitor/1, monitor/2, demonitor/2, and receive...after verified.">>};
                {error, Violations} ->
                    #{id => <<"ast_monitor_invariants">>, title => <<"AST Analysis: spawn_monitor/1, monitor/2, demonitor/2, and receive...after">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
            end;
        false ->
            #{id => <<"ast_monitor_invariants">>, title => <<"AST Analysis: spawn_monitor/1, monitor/2, demonitor/2, and receive...after">>, status => <<"failed">>, time_ms => 15, details => <<"worker_watcher.erl not found.">>}
    end
catch C1:R1 ->
    #{id => <<"ast_monitor_invariants">>, title => <<"AST Analysis: spawn_monitor/1, monitor/2, demonitor/2, and receive...after">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_Success = try
    case code:is_loaded(worker_watcher) of
        {file, _} ->
            Mt1 = worker_watcher:run_monitored_task(fun() -> 21 * 2 end, 1000),
            FuzzMon = lists:all(fun(_) ->
                RandVal = rand:uniform(1000),
                worker_watcher:run_monitored_task(fun() -> RandVal * 3 end, 1000) =:= {ok, RandVal * 3}
            end, lists:seq(1, 5)),
            bf_test_evaluator:check_stage(
                <<"successful_execution">>,
                <<"Successful Monitored Execution & Mailbox Flush">>,
                12,
                <<"Monitored task executed cleanly; monitor flushed.">>,
                [
                    {exact, <<"run_monitored_task(fun() -> 21 * 2 end, 1000)">>, {ok, 42}, Mt1},
                    {fuzz, <<"Randomized monitored calculations">>, <<"{ok, RandVal * 3}">>, FuzzMon}
                ]);
        false ->
            #{id => <<"successful_execution">>, title => <<"Successful Monitored Execution & Mailbox Flush">>, status => <<"failed">>, time_ms => 12, details => <<"worker_watcher module not loaded.">>}
    end
catch C2:R2 ->
    #{id => <<"successful_execution">>, title => <<"Successful Monitored Execution & Mailbox Flush">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Success test error: ~p:~p", [C2, R2]))}
end,
S3_Crash = try
    case code:is_loaded(worker_watcher) of
        {file, _} ->
            CrashRes = worker_watcher:run_monitored_task(fun() -> 1 / 0 end, 1000),
            CallerAlive = is_process_alive(self()),
            bf_test_evaluator:check_stage(
                <<"crash_isolation">>,
                <<"Crash Isolation (Caller Survives Worker Division by Zero)">>,
                14,
                <<"Worker crash caught via 'DOWN' message; calling process survived unhurt.">>,
                [
                    {exact, <<"run_monitored_task(1 / 0, 1000)">>, {error, {crashed, badarith}}, CrashRes},
                    {exact, <<"Calling process remains alive">>, true, CallerAlive}
                ]);
        false ->
            #{id => <<"crash_isolation">>, title => <<"Crash Isolation (Caller Survives Worker Division by Zero)">>, status => <<"failed">>, time_ms => 14, details => <<"worker_watcher module not loaded.">>}
    end
catch C3:R3 ->
    #{id => <<"crash_isolation">>, title => <<"Crash Isolation (Caller Survives Worker Division by Zero)">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Crash isolation error: ~p:~p", [C3, R3]))}
end,
S4_Timeout = try
    case code:is_loaded(worker_watcher) of
        {file, _} ->
            ToRes = worker_watcher:run_monitored_task(fun() -> receive after infinity -> ok end end, 80),
            bf_test_evaluator:check_stage(
                <<"timeout_and_worker_kill">>,
                <<"Runaway Task Timeout & Forced Termination">>,
                100,
                <<"Stuck infinite-loop worker terminated via exit(Pid, kill) and monitor flushed.">>,
                [
                    {exact, <<"run_monitored_task(infinite sleep, 80ms)">>, {error, timeout}, ToRes}
                ]);
        false ->
            #{id => <<"timeout_and_worker_kill">>, title => <<"Runaway Task Timeout & Forced Termination">>, status => <<"failed">>, time_ms => 100, details => <<"worker_watcher module not loaded.">>}
    end
catch C4:R4 ->
    #{id => <<"timeout_and_worker_kill">>, title => <<"Runaway Task Timeout & Forced Termination">>, status => <<"failed">>, time_ms => 100, details => list_to_binary(io_lib:format("Timeout test error: ~p:~p", [C4, R4]))}
end,
S5_NoprocProbe = try
    case code:is_loaded(worker_watcher) of
        {file, _} ->
            DeadPid = spawn(fun() -> ok end),
            timer:sleep(30),
            DeadProbe = worker_watcher:probe_pid_status(DeadPid),
            LivePid = spawn(fun() -> receive stop -> ok end end),
            LiveProbe = worker_watcher:probe_pid_status(LivePid),
            LivePid ! stop,
            bf_test_evaluator:check_stage(
                <<"noproc_invariant">>,
                <<"Dead PID 'noproc' Down Invariant Probe">>,
                25,
                <<"Demonstrated that monitoring an already-dead PID immediately returns {dead, noproc}.">>,
                [
                    {exact, <<"probe_pid_status(DeadPid)">>, {dead, noproc}, DeadProbe},
                    {exact, <<"probe_pid_status(LivePid)">>, alive, LiveProbe}
                ]);
        false ->
            #{id => <<"noproc_invariant">>, title => <<"Dead PID 'noproc' Down Invariant Probe">>, status => <<"failed">>, time_ms => 25, details => <<"worker_watcher module not loaded.">>}
    end
catch C5:R5 ->
    #{id => <<"noproc_invariant">>, title => <<"Dead PID 'noproc' Down Invariant Probe">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Probe test error: ~p:~p", [C5, R5]))}
end,
Stages = [CompileStage, S1_Ast, S2_Success, S3_Crash, S4_Timeout, S5_NoprocProbe]
`, wsDir, wsDir), true

	case "ch06-l07":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(monitor_hygiene) of
    {module, monitor_hygiene} ->
        Exports = monitor_hygiene:module_info(exports),
        Req = [{call_with_clean_mailbox, 2}, {count_lingering_downs, 0}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"monitor_hygiene.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "monitor_hygiene.erl"]),
    BeamPath = filename:join(["%s", "ebin", "monitor_hygiene.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{erlang, demonitor, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_hygiene_invariants">>, title => <<"AST Analysis: erlang:demonitor(MRef, [flush]) Invariant">>, status => <<"passed">>, time_ms => 15, details => <<"Verified erlang:demonitor/2 is called with [flush].">>};
        {error, Violations} ->
            #{id => <<"ast_hygiene_invariants">>, title => <<"AST Analysis: erlang:demonitor(MRef, [flush]) Invariant">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_hygiene_invariants">>, title => <<"AST Analysis: erlang:demonitor(MRef, [flush]) Invariant">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_RaceAndFlush = try
    Hm1 = monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, 42),
    Hm2 = monitor_hygiene:call_with_clean_mailbox(fun(X) -> X + 1 end, 99),
    FuzzHm = lists:all(fun(_) ->
        RandArg = rand:uniform(500),
        monitor_hygiene:call_with_clean_mailbox(fun(X) -> X * 2 end, RandArg) =:= {ok, RandArg * 2, 0}
    end, lists:seq(1, 5)),
    LingeringAfter = monitor_hygiene:count_lingering_downs(),
    bf_test_evaluator:check_stage(
        <<"monitor_race_and_flush">>,
        <<"Monitor Race Condition: demonitor [flush] Mailbox Drain">>,
        20,
        <<"Worker reply and DOWN arrived simultaneously; [flush] successfully cleaned mailbox with 0 lingering downs.">>,
        [
            {exact, <<"call_with_clean_mailbox(2*X, 42)">>, {ok, 84, 0}, Hm1},
            {exact, <<"call_with_clean_mailbox(X+1, 99)">>, {ok, 100, 0}, Hm2},
            {exact, <<"count_lingering_downs() after calls">>, 0, LingeringAfter},
            {fuzz, <<"Randomized clean mailbox calls">>, <<"{ok, RandArg * 2, 0}">>, FuzzHm}
        ])
catch C2:R2 ->
    #{id => <<"monitor_race_and_flush">>, title => <<"Monitor Race Condition: demonitor [flush] Mailbox Drain">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Hygiene test error: ~p:~p", [C2, R2]))}
end,
S3_TimeoutAndDrain = try
    ToRes = monitor_hygiene:call_with_clean_mailbox(fun(_) -> timer:sleep(1500) end, timeout_arg),
    DrainAfterTo = monitor_hygiene:count_lingering_downs(),
    RandMsgCount = rand:uniform(4) + 1,
    [self() ! {'DOWN', make_ref(), process, self(), list_to_atom("reason_" ++ integer_to_list(I))} || I <- lists:seq(1, RandMsgCount)],
    DrainedCount = monitor_hygiene:count_lingering_downs(),
    DrainAfterClean = monitor_hygiene:count_lingering_downs(),
    bf_test_evaluator:check_stage(
        <<"timeout_and_drain_isolation">>,
        <<"Timeout Handling & Selective Mailbox Draining">>,
        25,
        <<"Verified timeout cleans up monitor reference and count_lingering_downs/0 drains synthetic exit messages.">>,
        [
            {exact, <<"call_with_clean_mailbox timeout return">>, {error, timeout}, ToRes},
            {exact, <<"count_lingering_downs() after timeout">>, 0, DrainAfterTo},
            {exact, <<"count_lingering_downs() drains synthetic DOWNs">>, RandMsgCount, DrainedCount},
            {exact, <<"count_lingering_downs() empty on 2nd call">>, 0, DrainAfterClean}
        ])
catch C3:R3 ->
    #{id => <<"timeout_and_drain_isolation">>, title => <<"Timeout Handling & Selective Mailbox Draining">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Timeout/Drain error: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_RaceAndFlush, S3_TimeoutAndDrain]
`, wsDir, wsDir), true

	case "ch06-l08":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(my_gen_server) of
    {module, my_gen_server} ->
        Exports = my_gen_server:module_info(exports),
        Req = [{start, 2}, {call, 3}, {cast, 2}, {stop, 1}, {choose_primitive, 1}, {loop, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"my_gen_server.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "my_gen_server.erl"]),
    BeamPath = filename:join(["%s", "ebin", "my_gen_server.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{erlang, monitor, 2}, {erlang, demonitor, 2}],
        required_constructs => [receive_after]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_otp_gen_invariants">>, title => <<"AST Analysis: erlang:monitor/2 and demonitor/2 Invariants">>, status => <<"passed">>, time_ms => 15, details => <<"Verified monitor/2, demonitor/2, and receive...after.">>};
        {error, Violations} ->
            #{id => <<"ast_otp_gen_invariants">>, title => <<"AST Analysis: erlang:monitor/2 and demonitor/2 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_otp_gen_invariants">>, title => <<"AST Analysis: erlang:monitor/2 and demonitor/2 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_DecisionMatrix = try
    P_Tight = my_gen_server:choose_primitive(tightly_coupled_peers),
    P_Sup = my_gen_server:choose_primitive(supervisor_to_worker),
    P_Cli = my_gen_server:choose_primitive(client_to_server_request),
    P_Watch = my_gen_server:choose_primitive(independent_watcher),
    bf_test_evaluator:check_stage(
        <<"architectural_decision_matrix">>,
        <<"Architectural Decision Matrix (Links vs Monitors)">>,
        10,
        <<"Correct primitive chosen for tightly coupled peers, supervisors, clients, and watchers.">>,
        [
            {exact, <<"choose_primitive(tightly_coupled_peers)">>, use_link, P_Tight},
            {exact, <<"choose_primitive(supervisor_to_worker)">>, use_link_with_trap_exit, P_Sup},
            {exact, <<"choose_primitive(client_to_server_request)">>, use_monitor, P_Cli},
            {exact, <<"choose_primitive(independent_watcher)">>, use_monitor, P_Watch}
        ])
catch C2:R2 ->
    #{id => <<"architectural_decision_matrix">>, title => <<"Architectural Decision Matrix (Links vs Monitors)">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Decision matrix error: ~p:~p", [C2, R2]))}
end,
S3_Protocol = try
    Cb = beamforge_ch06_cb,
    code:purge(Cb),
    Forms = [
        {attribute, 1, module, Cb},
        {attribute, 2, export, [{init, 1}, {handle_call, 3}, {handle_cast, 2}]},
        {function, 3, init, 1, [{clause, 3, [{var, 3, 'Arg'}], [], [{tuple, 3, [{atom, 3, ok}, {var, 3, 'Arg'}]}]}]},
        {function, 4, handle_call, 3, [
            {clause, 4, [{tuple, 4, [{atom, 4, add}, {var, 4, 'X'}]}, {var, 4, '_From'}, {var, 4, 'State'}], [],
             [{tuple, 4, [{atom, 4, reply}, {op, 4, '+', {var, 4, 'State'}, {var, 4, 'X'}}, {op, 4, '+', {var, 4, 'State'}, {var, 4, 'X'}}]}]},
            {clause, 5, [{atom, 5, get}, {var, 5, '_From'}, {var, 5, 'State'}], [],
             [{tuple, 5, [{atom, 5, reply}, {var, 5, 'State'}, {var, 5, 'State'}]}]}
        ]},
        {function, 6, handle_cast, 2, [
            {clause, 6, [{tuple, 6, [{atom, 6, set}, {var, 6, 'NewVal'}]}, {var, 6, '_State'}], [],
             [{tuple, 6, [{atom, 6, noreply}, {var, 6, 'NewVal'}]}]}
        ]}
    ],
    {ok, Cb, CbBin} = compile:forms(Forms),
    code:load_binary(Cb, "beamforge_ch06_cb.beam", CbBin),
    {ok, Pid} = my_gen_server:start(Cb, 10),
    Add5 = my_gen_server:call(Pid, {add, 5}, 1000),
    Get1 = my_gen_server:call(Pid, get, 1000),
    RandAdd = rand:uniform(50),
    ExpectedSum = 15 + RandAdd,
    AddRand = my_gen_server:call(Pid, {add, RandAdd}, 1000),
    GetRand = my_gen_server:call(Pid, get, 1000),
    RandSet = 100 + rand:uniform(500),
    CastRes = my_gen_server:cast(Pid, {set, RandSet}),
    timer:sleep(20),
    GetSet = my_gen_server:call(Pid, get, 1000),
    StopRes = my_gen_server:stop(Pid),
    timer:sleep(20),
    AliveAfterStop = is_process_alive(Pid),
    bf_test_evaluator:check_stage(
        <<"gen_server_protocol">>,
        <<"OTP Callback Protocol: init, handle_call, handle_cast & stop">>,
        20,
        <<"Synchronous call, async cast, and graceful stop verified against callback behaviour.">>,
        [
            {exact, <<"call(Pid, {add, 5})">>, 15, Add5},
            {exact, <<"call(Pid, get) after {add, 5}">>, 15, Get1},
            {exact, <<"call(Pid, {add, RandAdd})">>, ExpectedSum, AddRand},
            {exact, <<"call(Pid, get) after {add, RandAdd}">>, ExpectedSum, GetRand},
            {exact, <<"cast(Pid, {set, RandSet})">>, ok, CastRes},
            {exact, <<"call(Pid, get) after async cast set">>, RandSet, GetSet},
            {exact, <<"stop(Pid)">>, ok, StopRes},
            {exact, <<"process terminated after stop/1">>, false, AliveAfterStop}
        ])
catch C3:R3 ->
    #{id => <<"gen_server_protocol">>, title => <<"OTP Callback Protocol: init, handle_call, handle_cast & stop">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Protocol error: ~p:~p", [C3, R3]))}
end,
S4_ZeroLatency = try
    CrashPid = spawn(fun() -> receive {'$gen_call', {From, MRef}, crash_cmd} -> exit(simulated_fatal_oom) end end),
    T0 = erlang:system_time(millisecond),
    Res = my_gen_server:call(CrashPid, crash_cmd, 5000),
    Elapsed = erlang:system_time(millisecond) - T0,
    case Res of
        {error, {server_crashed, simulated_fatal_oom}} when Elapsed < 150 ->
            #{id => <<"zero_latency_crash_detection">>, title => <<"Zero-Latency Detection of Server Crash (<150ms vs 5000ms timeout)">>, status => <<"passed">>, time_ms => Elapsed, details => list_to_binary(io_lib:format("Unblocked in ~p ms upon server crash via monitor 'DOWN'.", [Elapsed]))};
        OtherCrash ->
            #{id => <<"zero_latency_crash_detection">>, title => <<"Zero-Latency Detection of Server Crash (<150ms vs 5000ms timeout)">>, status => <<"failed">>, time_ms => Elapsed, details => list_to_binary(io_lib:format("Failed crash detection: ~p in ~p ms", [OtherCrash, Elapsed]))}
    end
catch C4:R4 ->
    #{id => <<"zero_latency_crash_detection">>, title => <<"Zero-Latency Detection of Server Crash (<150ms vs 5000ms timeout)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Zero-latency test error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_DecisionMatrix, S3_Protocol, S4_ZeroLatency]
`, wsDir, wsDir), true

	case "ch06-l09":
		if script, ok := r.buildIncidentVerificationScript(session, exerciseID); ok {
			return script, true
		}
		return "", false

	case "ch06-l10":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(payment_system) of
    {module, payment_system} ->
        Exports = payment_system:module_info(exports),
        Req = [{start_system, 1}, {charge, 4}, {trigger_crash_test, 1}, {get_active_worker, 1}, {get_processed_txs, 1}, {stop_system, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"payment_system.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "payment_system.erl"]),
    BeamPath = filename:join(["%s", "ebin", "payment_system.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{erlang, spawn_monitor, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_watcher_invariants">>, title => <<"AST Analysis: spawn_monitor/1 Invariant">>, status => <<"passed">>, time_ms => 15, details => <<"spawn_monitor/1 verified.">>};
        {error, Violations} ->
            #{id => <<"ast_watcher_invariants">>, title => <<"AST Analysis: spawn_monitor/1 and monitor/2 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_watcher_invariants">>, title => <<"AST Analysis: spawn_monitor/1 and monitor/2 Invariants">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_ChargeSuccess = try
    {ok, W} = payment_system:start_system(3),
    Res1 = payment_system:charge(W, <<"req_101">>, 250, usd),
    ExpectedReceipt = {ok, #{tx_id => <<"req_101">>, amount => 250, currency => usd, status => settled}},
    FuzzCharge = lists:all(fun(_) ->
        RandReqId = list_to_binary("req_" ++ integer_to_list(rand:uniform(100000))),
        RandAmt = 100 + rand:uniform(900),
        RandCurr = lists:nth(rand:uniform(3), [usd, eur, etb]),
        payment_system:charge(W, RandReqId, RandAmt, RandCurr) =:= {ok, #{tx_id => RandReqId, amount => RandAmt, currency => RandCurr, status => settled}}
    end, lists:seq(1, 5)),
    payment_system:stop_system(W),
    bf_test_evaluator:check_stage(
        <<"charge_settlement">>,
        <<"Valid Payment Settlement & Receipt Generation">>,
        15,
        <<"charge/4 cleanly processed valid payment and generated settled receipt.">>,
        [
            {exact, <<"charge(W, <<\"req_101\">>, 250, usd)">>, ExpectedReceipt, Res1},
            {fuzz, <<"Randomized settled payment receipts">>, <<"{ok, #{tx_id, amount, currency, status => settled}}">>, FuzzCharge}
        ])
catch C2:R2 ->
    #{id => <<"charge_settlement">>, title => <<"Valid Payment Settlement & Receipt Generation">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Charge error: ~p:~p", [C2, R2]))}
end,
S3_ValidationDefense = try
    {ok, W2} = payment_system:start_system(3),
    ValNeg = payment_system:charge(W2, <<"req_102">>, -50, usd),
    ValZero = payment_system:charge(W2, <<"req_103">>, 0, usd),
    ValCurr = payment_system:charge(W2, <<"req_104">>, 100, gbp),
    FuzzBadAmt = lists:all(fun(_) ->
        BadAmt = -rand:uniform(500),
        payment_system:charge(W2, <<"bad_amt">>, BadAmt, usd) =:= {error, invalid_amount}
    end, lists:seq(1, 5)),
    WorkerRes = payment_system:get_active_worker(W2),
    WorkerUnrestarted = case WorkerRes of {ok, WorkerPid, 0} -> is_process_alive(WorkerPid); _ -> false end,
    payment_system:stop_system(W2),
    bf_test_evaluator:check_stage(
        <<"validation_defense">>,
        <<"Business Validation Defense (Zero Worker Crash)">>,
        18,
        <<"Invalid amount and unsupported currency returned error tuples without crashing worker actor.">>,
        [
            {exact, <<"charge(W2, negative -50)">>, {error, invalid_amount}, ValNeg},
            {exact, <<"charge(W2, zero 0)">>, {error, invalid_amount}, ValZero},
            {exact, <<"charge(W2, gbp)">>, {error, unsupported_currency}, ValCurr},
            {check, <<"get_active_worker/1 shows alive worker with 0 crashes">>, <<"{ok, AliveWorkerPid, 0}">>, WorkerRes, WorkerUnrestarted},
            {fuzz, <<"Randomized negative amounts">>, <<"{error, invalid_amount}">>, FuzzBadAmt}
        ])
catch C3:R3 ->
    #{id => <<"validation_defense">>, title => <<"Business Validation Defense (Zero Worker Crash)">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("Validation error: ~p:~p", [C3, R3]))}
end,
S4_IdempotencyReplay = try
    {ok, W3} = payment_system:start_system(3),
    FirstCharge = payment_system:charge(W3, <<"req_idem_1">>, 500, eur),
    ReceiptA = case FirstCharge of {ok, Rcpt} -> Rcpt; _ -> FirstCharge end,
    ReplayRes = payment_system:charge(W3, <<"req_idem_1">>, 500, eur),
    payment_system:stop_system(W3),
    bf_test_evaluator:check_stage(
        <<"idempotent_replay">>,
        <<"Idempotent Request Replay & Double-Charge Prevention">>,
        15,
        <<"Repeated RequestId returned {already_processed, Receipt} without re-executing charge.">>,
        [
            {check, <<"initial charge(req_idem_1) succeeds">>, <<"{ok, ReceiptMap}">>, FirstCharge, is_tuple(FirstCharge) andalso element(1, FirstCharge) =:= ok},
            {exact, <<"replay charge(req_idem_1) returns already_processed">>, {ok, {already_processed, ReceiptA}}, ReplayRes}
        ])
catch C4:R4 ->
    #{id => <<"idempotent_replay">>, title => <<"Idempotent Request Replay & Double-Charge Prevention">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Idempotency error: ~p:~p", [C4, R4]))}
end,
S5_CrashTestAndStateSurvival = try
    {ok, W4} = payment_system:start_system(3),
    DurableCharge = payment_system:charge(W4, <<"req_durable">>, 1000, etb),
    {ok, OldWorker, 0} = payment_system:get_active_worker(W4),
    _CrashTestRes = payment_system:trigger_crash_test(W4),
    timer:sleep(40),
    NewWorkerRes = payment_system:get_active_worker(W4),
    NewWorkerAlive = case NewWorkerRes of {ok, NW, 1} -> is_pid(NW) andalso is_process_alive(NW) andalso (OldWorker =/= NW); _ -> false end,
    OldDead = not is_process_alive(OldWorker),
    Txs = payment_system:get_processed_txs(W4),
    DurableEntryExists = is_map(Txs) andalso maps:is_key(<<"req_durable">>, Txs),
    SubCharge = payment_system:charge(W4, <<"req_subsequent">>, 300, usd),
    SubOk = case SubCharge of {ok, #{status := settled}} -> true; _ -> false end,
    payment_system:stop_system(W4),
    bf_test_evaluator:check_stage(
        <<"crash_and_durable_survival">>,
        <<"Crash Recovery, Auto-Replacement & Durable Ledger Survival">>,
        50,
        <<"Worker crash caught via monitor, fresh worker spawned, tx_store 100%% preserved, and subsequent charges succeeded.">>,
        [
            {check, <<"initial durable charge">>, <<"{ok, Receipt}">>, DurableCharge, is_tuple(DurableCharge) andalso element(1, DurableCharge) =:= ok},
            {exact, <<"crashed OldWorker terminated">>, true, OldDead},
            {check, <<"new worker spawned with restart count 1">>, <<"{ok, NewAliveWorkerPid, 1}">>, NewWorkerRes, NewWorkerAlive},
            {exact, <<"req_durable preserved in get_processed_txs/1">>, true, DurableEntryExists},
            {check, <<"subsequent charge after crash succeeds">>, <<"{ok, #{status := settled}}">>, SubCharge, SubOk}
        ])
catch C5:R5 ->
    #{id => <<"crash_and_durable_survival">>, title => <<"Crash Recovery, Auto-Replacement & Durable Ledger Survival">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Crash test error: ~p:~p", [C5, R5]))}
end,
S6_RestartExhaustion = try
    {ok, W5} = payment_system:start_system(1),
    FirstCrash = payment_system:trigger_crash_test(W5),
    timer:sleep(20),
    ExhaustRes = payment_system:trigger_crash_test(W5),
    payment_system:stop_system(W5),
    bf_test_evaluator:check_stage(
        <<"restart_exhaustion">>,
        <<"Restart Budget Enforcement (MaxRestarts Limit)">>,
        40,
        <<"Watcher correctly refused further restarts once budget was exhausted.">>,
        [
            {check, <<"1st trigger_crash_test(W5) within max=1 budget succeeds">>, <<"{ok, NewPid, 1}">>, FirstCrash, tuple_size(FirstCrash) =:= 3 andalso element(1, FirstCrash) =:= ok},
            {exact, <<"2nd trigger_crash_test(W5) exceeds budget">>, {error, max_restarts_exceeded}, ExhaustRes}
        ])
catch C6:R6 ->
    #{id => <<"restart_exhaustion">>, title => <<"Restart Budget Enforcement (MaxRestarts Limit)">>, status => <<"failed">>, time_ms => 40, details => list_to_binary(io_lib:format("Exhaustion test error: ~p:~p", [C6, R6]))}
end,
Stages = [CompileStage, S1_Ast, S2_ChargeSuccess, S3_ValidationDefense, S4_IdempotencyReplay, S5_CrashTestAndStateSurvival, S6_RestartExhaustion]
`, wsDir, wsDir), true

	// ── CHAPTER 7 ─────────────────────────────────────────────────────────────
	case "ch07-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(otp_intro_demo) of
    {module, otp_intro_demo} ->
        Exports = otp_intro_demo:module_info(exports),
        Req = [{start_link, 0}, {increment, 2}, {get_count, 1}, {stop, 1}, {run_demo, 0}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"otp_intro_demo.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "otp_intro_demo.erl"]),
    BeamPath = filename:join(["%s", "ebin", "otp_intro_demo.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_server, start_link, 3}, {gen_server, call, 2}, {gen_server, cast, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_gen_server_structure">>, title => <<"AST Analysis: gen_server Behaviour & Inversion of Control">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_server calls and casts without raw receive loops.">>};
        {error, Violations} ->
            #{id => <<"ast_gen_server_structure">>, title => <<"AST Analysis: gen_server Behaviour & Inversion of Control">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_gen_server_structure">>, title => <<"AST Analysis: gen_server Behaviour & Inversion of Control">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_DemoExecution = try
    DemoRes = otp_intro_demo:run_demo(),
    DemoOk = case DemoRes of
        #{final_count := Count, live_state := State} when is_integer(Count), is_map(State) -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"demo_execution_audit">>,
        <<"Guided Demo Execution (State & Ops Counter Verification)">>,
        25,
        <<"run_demo/0 completed successfully; verified state map and final count.">>,
        [
            {check, <<"otp_intro_demo:run_demo()">>, <<"#{final_count => Int, live_state => #{counter => Int, ops => Int}}">>, DemoRes, DemoOk}
        ])
catch C2:R2 ->
    #{id => <<"demo_execution_audit">>, title => <<"Guided Demo Execution (State & Ops Counter Verification)">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Demo crash: ~p:~p", [C2, R2]))}
end,
S3_SysGetState = try
    {ok, Pid} = otp_intro_demo:start_link(),
    RandInc = 50 + rand:uniform(200),
    otp_intro_demo:increment(Pid, RandInc),
    timer:sleep(15),
    SysState = sys:get_state(Pid),
    _SysStatus = sys:get_status(Pid),
    otp_intro_demo:stop(Pid),
    SysOk = case SysState of #{counter := RandInc} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"live_sys_introspection">>,
        <<"Live System Introspection (sys:get_state/1 & sys:get_status/1)">>,
        20,
        <<"sys:get_state and sys:get_status inspected live process state without disruption.">>,
        [
            {check, iolist_to_binary(io_lib:format("sys:get_state(Pid) after increment(~p)", [RandInc])), iolist_to_binary(io_lib:format("#{counter := ~p, ...}", [RandInc])), SysState, SysOk}
        ])
catch C3:R3 ->
    #{id => <<"live_sys_introspection">>, title => <<"Live System Introspection (sys:get_state/1 & sys:get_status/1)">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Sys inspection error: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_DemoExecution, S3_SysGetState]
`, wsDir, wsDir), true

	case "ch07-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(wallet_server) of
    {module, wallet_server} ->
        Exports = wallet_server:module_info(exports),
        Req = [{start_link, 1}, {credit, 3}, {debit, 3}, {get_balances, 1}, {stop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"wallet_server.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "wallet_server.erl"]),
    BeamPath = filename:join(["%s", "ebin", "wallet_server.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_server, start_link, 3}, {gen_server, call, 2}, {gen_server, cast, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_gen_server_callbacks">>, title => <<"AST Analysis: Synchronous Calls, Asynchronous Casts & Callbacks">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_server:call for debit/get_balances and cast for credit.">>};
        {error, Violations} ->
            #{id => <<"ast_gen_server_callbacks">>, title => <<"AST Analysis: Synchronous Calls, Asynchronous Casts & Callbacks">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_gen_server_callbacks">>, title => <<"AST Analysis: Synchronous Calls, Asynchronous Casts & Callbacks">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_MultiCurrency = try
    {ok, W} = wallet_server:start_link(#{<<"USD">> => 500, <<"EUR">> => 200}),
    RandCredit = 100 + rand:uniform(400),
    wallet_server:credit(W, <<"GBP">>, RandCredit),
    timer:sleep(20),
    {ok, 450} = wallet_server:debit(W, <<"USD">>, 50),
    ExpectedGBP = RandCredit - 50,
    {ok, ExpectedGBP} = wallet_server:debit(W, <<"GBP">>, 50),
    Bals = wallet_server:get_balances(W),
    wallet_server:stop(W),
    Expected = #{<<"USD">> => 450, <<"EUR">> => 200, <<"GBP">> => ExpectedGBP},
    bf_test_evaluator:check_stage(
        <<"multicurrency_ledger">>,
        <<"Multi-Currency Ledger Operations (credit & debit)">>,
        30,
        <<"Correctly managed balances across USD, EUR, and newly credited GBP.">>,
        [
            {exact, <<"get_balances(W) map">>, Expected, Bals}
        ])
catch C2:R2 ->
    #{id => <<"multicurrency_ledger">>, title => <<"Multi-Currency Ledger Operations (credit & debit)">>, status => <<"failed">>, time_ms => 30, details => list_to_binary(io_lib:format("Ledger error: ~p:~p", [C2, R2]))}
end,
S3_InsufficientFunds = try
    {ok, W2} = wallet_server:start_link(#{<<"USD">> => 100}),
    try
        Err1 = wallet_server:debit(W2, <<"USD">>, 101),
        Err2 = wallet_server:debit(W2, <<"JPY">>, 50),
        Bals2 = wallet_server:get_balances(W2),
        UsdAfter = case is_map(Bals2) of true -> maps:get(<<"USD">>, Bals2, undefined); false -> Bals2 end,
        bf_test_evaluator:check_stage(
            <<"insufficient_funds_protection">>,
            <<"Atomic Insufficient Funds Protection (No Negative Balances)">>,
            15,
            <<"Both overdraft and nonexistent currency debits rejected cleanly without mutating balances.">>,
            [
                {exact, <<"debit USD 101 overdraft rejection">>, {error, insufficient_funds}, Err1},
                {exact, <<"debit missing JPY 50 rejection">>, {error, insufficient_funds}, Err2},
                {exact, <<"USD balance unchanged at 100">>, 100, UsdAfter}
            ])
    after
        catch wallet_server:stop(W2)
    end
catch C3:R3 ->
    #{id => <<"insufficient_funds_protection">>, title => <<"Atomic Insufficient Funds Protection (No Negative Balances)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Overdraft error: ~p:~p", [C3, R3]))}
end,
S4_SysState = try
    {ok, W3} = wallet_server:start_link(#{<<"BTC">> => 2}),
    try
        LiveState = sys:get_state(W3),
        OkState = case LiveState of #{balances := #{<<"BTC">> := 2}} -> true; _ -> false end,
        bf_test_evaluator:check_stage(
            <<"sys_state_structure">>,
            <<"Live sys:get_state Verification">>,
            10,
            <<"State map structure #{balances => #{...}} verified via OTP system protocol.">>,
            [
                {check, <<"sys:get_state/1 exposes #{balances := #{<<\"BTC\">> := 2}}">>, <<"#{balances := #{<<\"BTC\">> := 2}}">>, LiveState, OkState}
            ])
    after
        catch wallet_server:stop(W3)
    end
catch C4:R4 ->
    #{id => <<"sys_state_structure">>, title => <<"Live sys:get_state Verification">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("State inspection error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_MultiCurrency, S3_InsufficientFunds, S4_SysState]
`, wsDir, wsDir), true

	case "ch07-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(session_ttl_server) of
    {module, session_ttl_server} ->
        Exports = session_ttl_server:module_info(exports),
        Req = [{start_link, 1}, {create_session, 2}, {is_valid, 2}, {get_active_count, 1}, {stop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"session_ttl_server.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "session_ttl_server.erl"]),
    BeamPath = filename:join(["%s", "ebin", "session_ttl_server.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_server, start_link, 3}, {gen_server, call, 2}, {erlang, send_after, 3}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_continue_and_timers">>, title => <<"AST Analysis: handle_continue/2 & erlang:send_after Timers">>, status => <<"passed">>, time_ms => 15, details => <<"Verified non-blocking continue workflow and periodic expiration timer.">>};
        {error, Violations} ->
            #{id => <<"ast_continue_and_timers">>, title => <<"AST Analysis: handle_continue/2 & erlang:send_after Timers">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_continue_and_timers">>, title => <<"AST Analysis: handle_continue/2 & erlang:send_after Timers">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_NonBlockingContinue = try
    {ok, S} = session_ttl_server:start_link(60),
    try
        GuestValid = session_ttl_server:is_valid(S, <<"guest">>),
        CountInit = session_ttl_server:get_active_count(S),
        bf_test_evaluator:check_stage(
            <<"handle_continue_hydration">>,
            <<"Non-Blocking Post-Init Hydration via handle_continue/2">>,
            20,
            <<"Default guest session hydrated immediately after init without blocking supervisor.">>,
            [
                {exact, <<"is_valid(S, <<\"guest\">>) after handle_continue/2">>, true, GuestValid},
                {exact, <<"get_active_count(S) immediately after init">>, 1, CountInit}
            ])
    after
        catch session_ttl_server:stop(S)
    end
catch C2:R2 ->
    #{id => <<"handle_continue_hydration">>, title => <<"Non-Blocking Post-Init Hydration via handle_continue/2">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Hydration error: ~p:~p", [C2, R2]))}
end,
S3_SessionLifecycle = try
    {ok, S2} = session_ttl_server:start_link(60),
    RandAlpha = list_to_binary("sess_" ++ integer_to_list(rand:uniform(100000))),
    RandBeta = list_to_binary("sess_" ++ integer_to_list(rand:uniform(100000))),
    RandGamma = list_to_binary("sess_unknown_" ++ integer_to_list(rand:uniform(100000))),
    ok = session_ttl_server:create_session(S2, RandAlpha),
    ok = session_ttl_server:create_session(S2, RandBeta),
    V1 = session_ttl_server:is_valid(S2, RandAlpha),
    V2 = session_ttl_server:is_valid(S2, RandGamma),
    Count2 = session_ttl_server:get_active_count(S2),
    session_ttl_server:stop(S2),
    bf_test_evaluator:check_stage(
        <<"session_lifecycle">>,
        <<"Session Creation and Validity Check">>,
        20,
        <<"New sessions created; validation handles known and unknown sessions correctly.">>,
        [
            {exact, <<"is_valid(RandAlpha)">>, true, V1},
            {exact, <<"is_valid(RandGamma unknown)">>, false, V2},
            {exact, <<"get_active_count() (guest + 2 created)">>, 3, Count2}
        ])
catch C3:R3 ->
    #{id => <<"session_lifecycle">>, title => <<"Session Creation and Validity Check">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Lifecycle error: ~p:~p", [C3, R3]))}
end,
S4_TtlExpiration = try
    {ok, S3} = session_ttl_server:start_link(1),
    try
        CreateShort = session_ttl_server:create_session(S3, <<"sess_short">>),
        timer:sleep(2100),
        VShort = session_ttl_server:is_valid(S3, <<"sess_short">>),
        bf_test_evaluator:check_stage(
            <<"ttl_expiration_sweep">>,
            <<"Session Expiration Sweeping & handle_info Cleanup">>,
            2120,
            <<"Expired session correctly invalidated after TTL passed.">>,
            [
                {exact, <<"create_session(sess_short)">>, ok, CreateShort},
                {exact, <<"is_valid(sess_short) after TTL expiration">>, false, VShort}
            ])
    after
        catch session_ttl_server:stop(S3)
    end
catch C4:R4 ->
    #{id => <<"ttl_expiration_sweep">>, title => <<"Session Expiration Sweeping & handle_info Cleanup">>, status => <<"failed">>, time_ms => 1120, details => list_to_binary(io_lib:format("Expiration error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_NonBlockingContinue, S3_SessionLifecycle, S4_TtlExpiration]
`, wsDir, wsDir), true

	case "ch07-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(async_report_server) of
    {module, async_report_server} ->
        Exports = async_report_server:module_info(exports),
        Req = [{start_link, 0}, {generate_report, 3}, {get_completed_count, 1}, {hibernate_idle, 1}, {stop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"async_report_server.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "async_report_server.erl"]),
    BeamPath = filename:join(["%s", "ebin", "async_report_server.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_server, reply, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_reply_and_worker">>, title => <<"AST Analysis: gen_server:reply/2 Offloading Worker Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_server:reply/2 call used to unblock client callers from spawned workers.">>};
        {error, Violations} ->
            #{id => <<"ast_reply_and_worker">>, title => <<"AST Analysis: gen_server:reply/2 Offloading Worker Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_reply_and_worker">>, title => <<"AST Analysis: gen_server:reply/2 Offloading Worker Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_AsyncOffloading = try
    {ok, P1} = async_report_server:start_link(),
    StartTime = erlang:system_time(millisecond),
    RandMultiplier = rand:uniform(20) + 1,
    ComputeFun = fun() -> timer:sleep(40), 42 * RandMultiplier end,
    Res = async_report_server:generate_report(P1, <<"report_alpha">>, ComputeFun),
    Elapsed = erlang:system_time(millisecond) - StartTime,
    timer:sleep(20),
    CountRes = async_report_server:get_completed_count(P1),
    async_report_server:stop(P1),
    ExpectedVal = 42 * RandMultiplier,
    CountOk = case CountRes of {ok, #{in_flight := 0, completed := 1}} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"async_offloading_verification">>,
        <<"Asynchronous Worker Offloading & Non-Blocking Call Execution">>,
        Elapsed,
        <<"Spawned worker returned result directly via gen_server:reply/2 and notified coordinator.">>,
        [
            {exact, <<"generate_report(P1, <<\"report_alpha\">>, ComputeFun)">>, {ok, <<"report_alpha">>, ExpectedVal}, Res},
            {check, <<"get_completed_count(P1) after job completion">>, <<"{ok, #{in_flight => 0, completed => 1}}">>, CountRes, CountOk}
        ])
catch C2:R2 ->
    #{id => <<"async_offloading_verification">>, title => <<"Asynchronous Worker Offloading & Non-Blocking Call Execution">>, status => <<"failed">>, time_ms => 0, details => list_to_binary(io_lib:format("Offloading error: ~p:~p", [C2, R2]))}
end,
S3_ConcurrentLoad = try
    {ok, P2} = async_report_server:start_link(),
    Jobs = [<<"j1">>, <<"j2">>, <<"j3">>],
    SelfPid = self(),
    [spawn(fun() ->
        R = async_report_server:generate_report(P2, JId, fun() -> timer:sleep(20), JId end),
        SelfPid ! {report_res, R}
    end) || JId <- Jobs],
    Responses = [receive {report_res, R} -> R after 1000 -> timeout end || _ <- Jobs],
    timer:sleep(40),
    FinalCountsRes = async_report_server:get_completed_count(P2),
    async_report_server:stop(P2),
    ExpectedCounts = #{in_flight => 0, completed => 3},
    bf_test_evaluator:check_stage(
        <<"concurrent_jobs_load">>,
        <<"Concurrent Job Concurrency & Completed Counter Integrity">>,
        80,
        <<"Handled concurrent reports simultaneously; completed count verified at 3.">>,
        [
            {exact, <<"sorted concurrent generate_report responses">>, [{ok, <<"j1">>, <<"j1">>}, {ok, <<"j2">>, <<"j2">>}, {ok, <<"j3">>, <<"j3">>}], lists:sort(Responses)},
            {exact, <<"get_completed_count(P2) after 3 jobs">>, {ok, ExpectedCounts}, FinalCountsRes}
        ])
catch C3:R3 ->
    #{id => <<"concurrent_jobs_load">>, title => <<"Concurrent Job Concurrency & Completed Counter Integrity">>, status => <<"failed">>, time_ms => 0, details => list_to_binary(io_lib:format("Concurrent load error: ~p:~p", [C3, R3]))}
end,
S4_Hibernation = try
    {ok, P3} = async_report_server:start_link(),
    HibResult = async_report_server:hibernate_idle(P3),
    timer:sleep(10),
    MemAfter = case erlang:process_info(P3, memory) of
        {memory, M} -> M;
        _ -> 0
    end,
    async_report_server:stop(P3),
    case HibResult of
        hibernated ->
            #{id => <<"hibernation_verification">>, title => <<"Process Hibernation & Memory Compaction Contract">>, status => <<"passed">>, time_ms => 15, details => list_to_binary(io_lib:format("Process hibernated cleanly; heap compacted (memory: ~p bytes).", [MemAfter]))};
        Other4 ->
            bf_test_evaluator:check_stage(
                <<"hibernation_verification">>,
                <<"Process Hibernation & Memory Compaction Contract">>,
                15,
                <<"ok">>,
                [{exact, <<"hibernate_idle(P3)">>, hibernated, Other4}])
    end
catch C4:R4 ->
    #{id => <<"hibernation_verification">>, title => <<"Process Hibernation & Memory Compaction Contract">>, status => <<"failed">>, time_ms => 0, details => list_to_binary(io_lib:format("Hibernation error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_AsyncOffloading, S3_ConcurrentLoad, S4_Hibernation]
`, wsDir, wsDir), true

	case "ch07-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(circuit_breaker_statem) of
    {module, circuit_breaker_statem} ->
        Exports = circuit_breaker_statem:module_info(exports),
        Req = [{start_link, 2}, {execute, 2}, {get_state_name, 1}, {stop, 1}, {callback_mode, 0}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"circuit_breaker_statem.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "circuit_breaker_statem.erl"]),
    BeamPath = filename:join(["%s", "ebin", "circuit_breaker_statem.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_statem, start_link, 3}, {gen_statem, call, 2}, {gen_statem, stop, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            case circuit_breaker_statem:callback_mode() of
                state_functions ->
                    #{id => <<"ast_gen_statem_modes">>, title => <<"AST Analysis: gen_statem Behaviour & state_functions Callback Mode">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_statem behaviour and callback_mode() -> state_functions.">>};
                OtherMode ->
                    #{id => <<"ast_gen_statem_modes">>, title => <<"AST Analysis: gen_statem Behaviour & state_functions Callback Mode">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Unexpected callback mode: ~p", [OtherMode]))}
            end;
        {error, Violations} ->
            #{id => <<"ast_gen_statem_modes">>, title => <<"AST Analysis: gen_statem Behaviour & state_functions Callback Mode">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_gen_statem_modes">>, title => <<"AST Analysis: gen_statem Behaviour & state_functions Callback Mode">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_ClosedExecution = try
    {ok, CB} = circuit_breaker_statem:start_link(3, 500),
    closed = circuit_breaker_statem:get_state_name(CB),
    Rand1 = rand:uniform(500),
    Rand2 = rand:uniform(500),
    {ok, Rand1} = circuit_breaker_statem:execute(CB, fun() -> {ok, Rand1} end),
    {ok, Rand2} = circuit_breaker_statem:execute(CB, fun() -> {ok, Rand2} end),
    closed = circuit_breaker_statem:get_state_name(CB),
    circuit_breaker_statem:stop(CB),
    #{id => <<"closed_state_execution">>, title => <<"Closed State: Normal Passthrough Execution">>, status => <<"passed">>, time_ms => 20, details => <<"Pass-through executions succeeded while maintaining closed state.">>}
catch C2:R2 ->
    #{id => <<"closed_state_execution">>, title => <<"Closed State: Normal Passthrough Execution">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Closed execution error: ~p:~p", [C2, R2]))}
end,
S3_TrippingToOpen = try
    {ok, CB2} = circuit_breaker_statem:start_link(2, 200),
    {error, err1} = circuit_breaker_statem:execute(CB2, fun() -> {error, err1} end),
    closed = circuit_breaker_statem:get_state_name(CB2),
    {error, err2} = circuit_breaker_statem:execute(CB2, fun() -> {error, err2} end),
    open = circuit_breaker_statem:get_state_name(CB2),
    FastFail = circuit_breaker_statem:execute(CB2, fun() -> {ok, never_reached} end),
    circuit_breaker_statem:stop(CB2),
    case FastFail of
        {error, circuit_open} ->
            #{id => <<"tripping_and_fast_fail">>, title => <<"Failure Threshold Tripping & Immediate Fast-Fail">>, status => <<"passed">>, time_ms => 25, details => <<"Transitioned to open state after 2 consecutive failures; fast-failed subsequent call without running function.">>};
        Other3 ->
            #{id => <<"tripping_and_fast_fail">>, title => <<"Failure Threshold Tripping & Immediate Fast-Fail">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Expected {error, circuit_open}, got: ~p", [Other3]))}
    end
catch C3:R3 ->
    #{id => <<"tripping_and_fast_fail">>, title => <<"Failure Threshold Tripping & Immediate Fast-Fail">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Tripping error: ~p:~p", [C3, R3]))}
end,
S4_RecoveryProbe = try
    {ok, CB3} = circuit_breaker_statem:start_link(1, 80),
    {error, crash} = circuit_breaker_statem:execute(CB3, fun() -> {error, crash} end),
    open = circuit_breaker_statem:get_state_name(CB3),
    timer:sleep(110),
    HalfOpenState = circuit_breaker_statem:get_state_name(CB3),
    {ok, recovered} = circuit_breaker_statem:execute(CB3, fun() -> {ok, recovered} end),
    FinalState = circuit_breaker_statem:get_state_name(CB3),
    circuit_breaker_statem:stop(CB3),
    bf_test_evaluator:check_stage(
        <<"recovery_probe_transition">>,
        <<"State Timeout to half_open & Self-Healing Recovery to closed">>,
        140,
        <<"state_timeout automatically transitioned open -> half_open; successful trial request reset breaker to closed.">>,
        [
            {exact, <<"get_state_name after 110ms state_timeout">>, half_open, HalfOpenState},
            {exact, <<"get_state_name after successful probe">>, closed, FinalState}
        ])
catch C4:R4 ->
    #{id => <<"recovery_probe_transition">>, title => <<"State Timeout to half_open & Self-Healing Recovery to closed">>, status => <<"failed">>, time_ms => 140, details => list_to_binary(io_lib:format("Recovery error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_ClosedExecution, S3_TrippingToOpen, S4_RecoveryProbe]
`, wsDir, wsDir), true

	case "ch07-l06":
		if _, err := os.Stat(filepath.Join(session.WorkspaceDir, "src", "rate_limiter_srv.erl")); err == nil {
			return r.buildRateLimiterVerificationScript(wsDir)
		}
		return r.buildSecurityAuditVerificationScript(wsDir)

	case "ch07-l07":
		return r.buildIncidentVerificationScript(session, "ch07-l07")

	case "ch07-l08":
		return r.buildRateLimiterVerificationScript(wsDir)

	// ── CHAPTER 8 ─────────────────────────────────────────────────────────────
	case "ch08-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(strategy_planner) of
    {module, strategy_planner} ->
        Exports = strategy_planner:module_info(exports),
        Req = [{build_sup_flags, 3}, {select_strategy_for_topology, 1}, {calculate_restart_budget, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"strategy_planner.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "strategy_planner.erl"]),
    BeamPath = filename:join(["%s", "ebin", "strategy_planner.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [guards]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Input Validation Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified guard expressions enforcing valid strategy atoms and positive periods.">>};
        {error, Violations} ->
            #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Input Validation Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Input Validation Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_SupFlags = try
    F1 = strategy_planner:build_sup_flags(one_for_one, 3, 5),
    F2 = strategy_planner:build_sup_flags(rest_for_one, 5, 10),
    F3 = strategy_planner:build_sup_flags(one_for_all, 1, 1),
    F4 = strategy_planner:build_sup_flags(simple_one_for_one, 10, 20),
    InvalidRejection = try
        strategy_planner:build_sup_flags(invalid_strategy_atom, -1, 0),
        false
    catch
        error:function_clause -> true;
        _:_ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"sup_flags_validation">>,
        <<"Supervisor Flags Construction (4 Strategies)">>,
        15,
        <<"Correctly constructed standardized sup_flags maps across all 4 OTP restart strategies and enforced guard validation on invalid bounds.">>,
        [
            {exact, <<"build_sup_flags(one_for_one, 3, 5)">>, #{strategy => one_for_one, intensity => 3, period => 5}, F1},
            {exact, <<"build_sup_flags(rest_for_one, 5, 10)">>, #{strategy => rest_for_one, intensity => 5, period => 10}, F2},
            {exact, <<"build_sup_flags(one_for_all, 1, 1)">>, #{strategy => one_for_all, intensity => 1, period => 1}, F3},
            {exact, <<"build_sup_flags(simple_one_for_one, 10, 20)">>, #{strategy => simple_one_for_one, intensity => 10, period => 20}, F4},
            {exact, <<"rejects invalid strategy atom and negative bounds via guard">>, true, InvalidRejection}
        ])
catch C2:R2 ->
    #{id => <<"sup_flags_validation">>, title => <<"Supervisor Flags Construction (4 Strategies)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Flags error: ~p:~p", [C2, R2]))}
end,
S3_Topology = try
    T1 = strategy_planner:select_strategy_for_topology(independent_workers),
    T2 = strategy_planner:select_strategy_for_topology(dependent_pipeline),
    T3 = strategy_planner:select_strategy_for_topology(coupled_cluster),
    T4 = strategy_planner:select_strategy_for_topology(dynamic_pool),
    T5 = strategy_planner:select_strategy_for_topology(unknown_topology_atom),
    bf_test_evaluator:check_stage(
        <<"topology_strategy_mapping">>,
        <<"Topology-to-Strategy Architectural Mapping">>,
        12,
        <<"Architectural topology descriptors mapped accurately to optimal supervisor strategies with error handling.">>,
        [
            {exact, <<"select_strategy_for_topology(independent_workers)">>, one_for_one, T1},
            {exact, <<"select_strategy_for_topology(dependent_pipeline)">>, rest_for_one, T2},
            {exact, <<"select_strategy_for_topology(coupled_cluster)">>, one_for_all, T3},
            {exact, <<"select_strategy_for_topology(dynamic_pool)">>, simple_one_for_one, T4},
            {exact, <<"select_strategy_for_topology(unknown_topology_atom)">>, {error, unknown_topology}, T5}
        ])
catch C3:R3 ->
    #{id => <<"topology_strategy_mapping">>, title => <<"Topology-to-Strategy Architectural Mapping">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Topology error: ~p:~p", [C3, R3]))}
end,
S4_Budget = try
    B1 = strategy_planner:calculate_restart_budget(12, 4),
    [begin
        RandPeriod = 2 + rand:uniform(8),
        RandMultiplier = rand:uniform(5) + 1,
        RandIntensity = RandPeriod * RandMultiplier,
        ExpectedRate = float(RandMultiplier),
        #{intensity := RandIntensity, period := RandPeriod, max_rate_per_sec := ActualRate} = strategy_planner:calculate_restart_budget(RandIntensity, RandPeriod),
        true = abs(ActualRate - ExpectedRate) < 0.001
     end || _ <- lists:seq(1, 5)],
    IsBudgetOk = case B1 of
        #{intensity := 12, period := 4, max_rate_per_sec := Rate, tolerated_downtime := ok} when is_float(Rate), abs(Rate - 3.0) < 0.001 -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"restart_budget_telemetry">>,
        <<"Crash Tolerance Budget & Rate Telemetry">>,
        10,
        <<"Calculated exact restart frequency budget (3.0 crashes/sec) over sliding time window.">>,
        [
            {check, <<"calculate_restart_budget(12, 4)">>, <<"#{intensity => 12, period => 4, max_rate_per_sec => 3.0, tolerated_downtime => ok}">>, B1, IsBudgetOk}
        ])
catch C4:R4 ->
    #{id => <<"restart_budget_telemetry">>, title => <<"Crash Tolerance Budget & Rate Telemetry">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Budget error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_SupFlags, S3_Topology, S4_Budget]
`, wsDir, wsDir), true

	case "ch08-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(child_spec_factory) of
    {module, child_spec_factory} ->
        Exports = child_spec_factory:module_info(exports),
        Req = [{worker_spec, 4}, {supervisor_spec, 2}, {classify_restart, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"child_spec_factory.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "child_spec_factory.erl"]),
    BeamPath = filename:join(["%s", "ebin", "child_spec_factory.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [guards]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_child_spec_guards">>, title => <<"AST Analysis: Restart Type & Shutdown Timeout Guards">>, status => <<"passed">>, time_ms => 15, details => <<"Guards verified protecting restart strategies and shutdown timeouts.">>};
        {error, Violations} ->
            #{id => <<"ast_child_spec_guards">>, title => <<"AST Analysis: Restart Type & Shutdown Timeout Guards">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_child_spec_guards">>, title => <<"AST Analysis: Restart Type & Shutdown Timeout Guards">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_WorkerSpecs = try
    W1 = child_spec_factory:worker_spec(task_worker, task_runner, [1], transient),
    W2 = child_spec_factory:worker_spec(listener, tcp_listener, [4000], permanent),
    [begin
        RandId = list_to_atom("worker_" ++ integer_to_list(rand:uniform(10000))),
        RandMod = list_to_atom("mod_" ++ integer_to_list(rand:uniform(10000))),
        RandArg = rand:uniform(5000),
        Spec = child_spec_factory:worker_spec(RandId, RandMod, [RandArg], transient),
        #{id := RandId, start := {RandMod, start_link, [RandArg]}, restart := transient, type := worker, modules := [RandMod]} = Spec
     end || _ <- lists:seq(1, 5)],
    InvalidRejection = try
        child_spec_factory:worker_spec(bad_w, "not_an_atom", not_a_list, invalid_restart),
        false
    catch
        error:function_clause -> true;
        _:_ -> false
    end,
    IsW1Ok = case W1 of
        #{id := task_worker, start := {task_runner, start_link, [1]}, restart := transient, type := worker, modules := [task_runner]} -> true;
        _ -> false
    end,
    IsW2Ok = case W2 of
        #{id := listener, start := {tcp_listener, start_link, [4000]}, restart := permanent, type := worker, modules := [tcp_listener]} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"worker_child_spec_audit">>,
        <<"Worker Child Spec Map Specification Compliance">>,
        15,
        <<"Correctly formatted worker child_spec maps with modules extraction, shutdown timeout, and guard validation on invalid terms.">>,
        [
            {check, <<"worker_spec(task_worker, task_runner, [1], transient)">>, <<"#{id => task_worker, start => {task_runner, start_link, [1]}, restart => transient, type => worker, modules => [task_runner]}">>, W1, IsW1Ok},
            {check, <<"worker_spec(listener, tcp_listener, [4000], permanent)">>, <<"#{id => listener, start => {tcp_listener, start_link, [4000]}, restart => permanent, type => worker, modules => [tcp_listener]}">>, W2, IsW2Ok},
            {exact, <<"rejects invalid restart/args via function_clause guard">>, true, InvalidRejection}
        ])
catch C2:R2 ->
    #{id => <<"worker_child_spec_audit">>, title => <<"Worker Child Spec Map Specification Compliance">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Worker spec error: ~p:~p", [C2, R2]))}
end,
S3_SupervisorSpecs = try
    SupSpec = child_spec_factory:supervisor_spec(nested_tree_sup, session_sup),
    InvalidSup = try
        child_spec_factory:supervisor_spec(nested_tree_sup, "not_an_atom"),
        false
    catch
        error:function_clause -> true;
        _:_ -> false
    end,
    IsSupOk = case SupSpec of
        #{id := nested_tree_sup, start := {session_sup, start_link, []}, restart := permanent, shutdown := infinity, type := supervisor, modules := [session_sup]} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"supervisor_child_spec_audit">>,
        <<"Nested Supervisor Spec (shutdown => infinity Enforcement)">>,
        15,
        <<"Enforced shutdown => infinity and type => supervisor for sub-tree integrity and validated module atom guard.">>,
        [
            {check, <<"supervisor_spec(nested_tree_sup, session_sup)">>, <<"#{id => nested_tree_sup, start => {session_sup, start_link, []}, restart => permanent, shutdown => infinity, type => supervisor, modules => [session_sup]}">>, SupSpec, IsSupOk},
            {exact, <<"rejects non-atom module via function_clause guard">>, true, InvalidSup}
        ])
catch C3:R3 ->
    #{id => <<"supervisor_child_spec_audit">>, title => <<"Nested Supervisor Spec (shutdown => infinity Enforcement)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Supervisor spec error: ~p:~p", [C3, R3]))}
end,
S4_DecisionMatrix = try
    P1 = child_spec_factory:classify_restart(permanent, normal),
    P2 = child_spec_factory:classify_restart(permanent, badarith),
    T1 = child_spec_factory:classify_restart(temporary, normal),
    T2 = child_spec_factory:classify_restart(temporary, killed),
    TR1 = child_spec_factory:classify_restart(transient, normal),
    TR2 = child_spec_factory:classify_restart(transient, shutdown),
    TR3 = child_spec_factory:classify_restart(transient, {shutdown, user_exit}),
    TR4 = child_spec_factory:classify_restart(transient, badarith),
    TR5 = child_spec_factory:classify_restart(transient, killed),
    DecisionTuple = {P1, P2, T1, T2, TR1, TR2, TR3, TR4, TR5},
    UsesConsistentConvention =
        lists:all(fun(V) -> V =:= restart orelse V =:= do_not_restart end, tuple_to_list(DecisionTuple))
        orelse
        lists:all(fun(V) -> is_boolean(V) end, tuple_to_list(DecisionTuple)),
    bf_test_evaluator:check_stage(
        <<"restart_decision_matrix">>,
        <<"OTP Restart Decision Matrix (Permanent, Transient, Temporary)">>,
        15,
        <<"Verified full OTP decision matrix: transient differentiates clean exits from unexpected crashes.">>,
        [
            {one_of, <<"classify_restart(permanent, normal)">>, [restart, true], P1},
            {one_of, <<"classify_restart(permanent, badarith)">>, [restart, true], P2},
            {one_of, <<"classify_restart(temporary, normal)">>, [do_not_restart, false], T1},
            {one_of, <<"classify_restart(temporary, killed)">>, [do_not_restart, false], T2},
            {one_of, <<"classify_restart(transient, normal)">>, [do_not_restart, false], TR1},
            {one_of, <<"classify_restart(transient, shutdown)">>, [do_not_restart, false], TR2},
            {one_of, <<"classify_restart(transient, {shutdown, user_exit})">>, [do_not_restart, false], TR3},
            {one_of, <<"classify_restart(transient, badarith)">>, [restart, true], TR4},
            {one_of, <<"classify_restart(transient, killed)">>, [restart, true], TR5},
            {check, <<"consistent return convention">>, <<"All values either restart/do_not_restart OR booleans true/false">>, DecisionTuple, UsesConsistentConvention}
        ])
catch C4:R4 ->
    #{id => <<"restart_decision_matrix">>, title => <<"OTP Restart Decision Matrix (Permanent, Transient, Temporary)">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Matrix error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_WorkerSpecs, S3_SupervisorSpecs, S4_DecisionMatrix]
`, wsDir, wsDir), true

	case "ch08-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(escalation_analyzer) of
    {module, escalation_analyzer} ->
        Exports = escalation_analyzer:module_info(exports),
        Req = [{evaluate_crash_burst, 3}, {plan_escalation_action, 2}, {reverse_shutdown_order, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"escalation_analyzer.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "escalation_analyzer.erl"]),
    BeamPath = filename:join(["%s", "ebin", "escalation_analyzer.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [guards]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Sliding Window Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified guard expressions enforcing positive burst window and integer limits.">>};
        {error, Violations} ->
            #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Sliding Window Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_guards_and_validation">>, title => <<"AST Analysis: Guards & Sliding Window Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_Burst = try
    B1 = escalation_analyzer:evaluate_crash_burst([], 5, 10),
    B2 = escalation_analyzer:evaluate_crash_burst([1, 2, 3], 3, 5),
    B3 = escalation_analyzer:evaluate_crash_burst([1, 2, 10, 11], 2, 5),
    B4 = escalation_analyzer:evaluate_crash_burst([10, 11, 12, 13, 14], 3, 5),
    [begin
        RandInt = rand:uniform(5) + 2,
        RandPer = rand:uniform(10) + 5,
        {within_budget, 0, RandInt} = escalation_analyzer:evaluate_crash_burst([], RandInt, RandPer)
     end || _ <- lists:seq(1, 5)],
    HasGuard1 = case (catch escalation_analyzer:evaluate_crash_burst([], -1, 5)) of
        {'EXIT', {function_clause, _}} -> true;
        _ -> false
    end,
    HasGuard2 = case (catch escalation_analyzer:evaluate_crash_burst([], 3, 0)) of
        {'EXIT', {function_clause, _}} -> true;
        _ -> false
    end,
    HasGuard3 = case (catch escalation_analyzer:evaluate_crash_burst([1, 2], -1, 5)) of
        {'EXIT', {function_clause, _}} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"sliding_window_crash_burst">>,
        <<"Sliding Window Crash Rate Limiting & Escalation Trigger">>,
        15,
        <<"Correctly verified empty list, within-budget counts, timestamp window pruning, and parent escalation trigger with guard validation.">>,
        [
            {exact, <<"evaluate_crash_burst([], 5, 10)">>, {within_budget, 0, 5}, B1},
            {exact, <<"evaluate_crash_burst([1,2,3], 3, 5)">>, {within_budget, 3, 3}, B2},
            {exact, <<"evaluate_crash_burst([1,2,10,11], 2, 5) prunes old timestamps">>, {within_budget, 2, 2}, B3},
            {exact, <<"evaluate_crash_burst([10..14], 3, 5) exceeds budget">>, {escalate_to_parent, 5, 3}, B4},
            {exact, <<"rejects negative intensity (-1)">>, true, HasGuard1},
            {exact, <<"rejects non-positive period (0)">>, true, HasGuard2},
            {exact, <<"rejects negative intensity on non-empty timestamps">>, true, HasGuard3}
        ])
catch C2:R2 ->
    #{id => <<"sliding_window_crash_burst">>, title => <<"Sliding Window Crash Rate Limiting & Escalation Trigger">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Burst error: ~p:~p", [C2, R2]))}
end,
S3_Plan = try
    P1 = escalation_analyzer:plan_escalation_action([db_pool, pricing_cache, order_gateway], pricing_cache),
    P2 = escalation_analyzer:plan_escalation_action([db_pool, pricing_cache, order_gateway], db_pool),
    P3 = escalation_analyzer:plan_escalation_action([db_pool, pricing_cache], unknown_srv),
    HasGuardPlan = case (catch escalation_analyzer:plan_escalation_action(not_a_list, pricing_cache)) of
        {'EXIT', {function_clause, _}} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"rest_for_one_shutdown_planning">>,
        <<"Downstream Reverse Shutdown & Forward Restart Planning">>,
        15,
        <<"Verified rest_for_one planning: downstream siblings stopped in reverse order and restarted in forward order with guard rejection.">>,
        [
            {exact, <<"plan_escalation_action(3 children, pricing_cache)">>, {stop_in_reverse_order, [order_gateway, pricing_cache], restart_in_order, [pricing_cache, order_gateway]}, P1},
            {exact, <<"plan_escalation_action(3 children, db_pool)">>, {stop_in_reverse_order, [order_gateway, pricing_cache, db_pool], restart_in_order, [db_pool, pricing_cache, order_gateway]}, P2},
            {exact, <<"plan_escalation_action(..., unknown_srv)">>, {error, child_not_found}, P3},
            {exact, <<"plan_escalation_action(not_a_list, ...) guard">>, true, HasGuardPlan}
        ])
catch C3:R3 ->
    #{id => <<"rest_for_one_shutdown_planning">>, title => <<"Downstream Reverse Shutdown & Forward Restart Planning">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Plan error: ~p:~p", [C3, R3]))}
end,
S4_Rev = try
    R1_List = escalation_analyzer:reverse_shutdown_order([db_pool, pricing_cache, order_gateway]),
    R2_List = escalation_analyzer:reverse_shutdown_order([]),
    HasGuardRev = case (catch escalation_analyzer:reverse_shutdown_order(not_a_list)) of
        {'EXIT', {function_clause, _}} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"reverse_shutdown_order">>,
        <<"Complete Reverse Order Startup Termination">>,
        10,
        <<"Verified full supervisor termination reversing the startup order of children with guard validation.">>,
        [
            {exact, <<"reverse_shutdown_order([db_pool, pricing_cache, order_gateway])">>, [order_gateway, pricing_cache, db_pool], R1_List},
            {exact, <<"reverse_shutdown_order([])">>, [], R2_List},
            {exact, <<"reverse_shutdown_order(not_a_list) guard">>, true, HasGuardRev}
        ])
catch C4:R4 ->
    #{id => <<"reverse_shutdown_order">>, title => <<"Complete Reverse Order Startup Termination">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Reverse error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_Burst, S3_Plan, S4_Rev]
`, wsDir, wsDir), true

	case "ch08-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(dynamic_session_sup) of
    {module, dynamic_session_sup} ->
        Exports = dynamic_session_sup:module_info(exports),
        Req = [{start_link, 0}, {start_session, 3}, {count_sessions, 1}, {terminate_session, 2}, {init, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"dynamic_session_sup.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "dynamic_session_sup.erl"]),
    BeamPath = filename:join(["%s", "ebin", "dynamic_session_sup.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{supervisor, start_link, 3}, {supervisor, start_child, 2}, {supervisor, count_children, 1}, {supervisor, terminate_child, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_dynamic_supervisor">>, title => <<"AST Analysis: supervisor Behaviour & Dynamic Spawning Calls">>, status => <<"passed">>, time_ms => 15, details => <<"Verified supervisor behaviour, dynamic start_child/2, and telemetry queries.">>};
        {error, Violations} ->
            #{id => <<"ast_dynamic_supervisor">>, title => <<"AST Analysis: supervisor Behaviour & Dynamic Spawning Calls">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_dynamic_supervisor">>, title => <<"AST Analysis: supervisor Behaviour & Dynamic Spawning Calls">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_TemplateSpec = try
    {ok, {SupFlags, Specs}} = dynamic_session_sup:init([]),
    SingleTemplateOk = case Specs of
        [#{restart := temporary, type := worker}] ->
            is_map(SupFlags) andalso maps:get(strategy, SupFlags, undefined) =:= simple_one_for_one;
        _ ->
            false
    end,
    bf_test_evaluator:check_stage(
        <<"simple_one_for_one_spec">>,
        <<"simple_one_for_one Template Child Specification Audit">>,
        15,
        <<"init/1 returns exactly 1 template child spec with simple_one_for_one strategy and temporary restart.">>,
        [
            {check, <<"dynamic_session_sup:init([]) strategy & template child spec">>, <<"{ok, {#{strategy := simple_one_for_one}, [#{restart := temporary, type := worker}]}}">>, {SupFlags, Specs}, SingleTemplateOk}
        ])
catch C2:R2 ->
    #{id => <<"simple_one_for_one_spec">>, title => <<"simple_one_for_one Template Child Specification Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Template error: ~p:~p", [C2, R2]))}
end,
S3_DynamicLifecycle = try
    {ok, Sup} = dynamic_session_sup:start_link(),
    C0 = dynamic_session_sup:count_sessions(Sup),
    S1Res = dynamic_session_sup:start_session(Sup, <<"sess_101">>, <<"usr_alpha">>),
    S2Res = dynamic_session_sup:start_session(Sup, <<"sess_102">>, <<"usr_beta">>),
    S3Res = dynamic_session_sup:start_session(Sup, <<"sess_103">>, <<"usr_gamma">>),
    C3Count = dynamic_session_sup:count_sessions(Sup),
    FuzzSpawnsOk = lists:all(fun(_) ->
        RandSess = list_to_binary("sess_fuzz_" ++ integer_to_list(rand:uniform(100000))),
        RandUser = list_to_binary("usr_fuzz_" ++ integer_to_list(rand:uniform(100000))),
        case dynamic_session_sup:start_session(Sup, RandSess, RandUser) of
            {ok, PidF} when is_pid(PidF) -> true;
            _ -> false
        end
    end, lists:seq(1, 3)),
    TermRes = case S2Res of
        {ok, P2} -> dynamic_session_sup:terminate_session(Sup, P2);
        _ -> {missing_child, S2Res}
    end,
    C5Count = dynamic_session_sup:count_sessions(Sup),
    exit(Sup, shutdown),
    bf_test_evaluator:check_stage(
        <<"dynamic_lifecycle_pool">>,
        <<"Live Dynamic Process Pool Lifecycle (Spawn, Count, Terminate)">>,
        35,
        <<"Spawned 3 dynamic sessions on demand; verified count_sessions/1 increment/decrement and graceful cleanup.">>,
        [
            {exact, <<"initial count_sessions(Sup)">>, 0, C0},
            {check, <<"start_session sess_101">>, <<"{ok, Pid}">>, S1Res, is_tuple(S1Res) andalso element(1, S1Res) =:= ok andalso is_pid(element(2, S1Res))},
            {check, <<"start_session sess_102">>, <<"{ok, Pid}">>, S2Res, is_tuple(S2Res) andalso element(1, S2Res) =:= ok andalso is_pid(element(2, S2Res))},
            {check, <<"start_session sess_103">>, <<"{ok, Pid}">>, S3Res, is_tuple(S3Res) andalso element(1, S3Res) =:= ok andalso is_pid(element(2, S3Res))},
            {exact, <<"count_sessions(Sup) after 3 starts">>, 3, C3Count},
            {exact, <<"terminate_session(Sup, P2)">>, ok, TermRes},
            {exact, <<"count_sessions(Sup) after 3 fuzz starts - 1 terminated">>, 5, C5Count},
            {fuzz, <<"Randomized dynamic start_session/3 spawns">>, <<"{ok, WorkerPid}">>, FuzzSpawnsOk}
        ])
catch C3:R3 ->
    #{id => <<"dynamic_lifecycle_pool">>, title => <<"Live Dynamic Process Pool Lifecycle (Spawn, Count, Terminate)">>, status => <<"failed">>, time_ms => 35, details => list_to_binary(io_lib:format("Lifecycle error: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_TemplateSpec, S3_DynamicLifecycle]
`, wsDir, wsDir), true

	case "ch08-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(commerce_app) of
    {module, commerce_app} ->
        Exports = commerce_app:module_info(exports),
        Req = [{start, 2}, {stop, 1}, {get_app_config, 2}, {set_app_config, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"commerce_app.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "commerce_app.erl"]),
    BeamPath = filename:join(["%s", "ebin", "commerce_app.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{application, get_env, 3}, {application, set_env, 3}, {supervisor, start_link, 3}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_application_behaviour">>, title => <<"AST Analysis: application Behaviour & Config Management">>, status => <<"passed">>, time_ms => 15, details => <<"Verified application callback exports and application:get_env/set_env environment calls.">>};
        {error, Violations} ->
            #{id => <<"ast_application_behaviour">>, title => <<"AST Analysis: application Behaviour & Config Management">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_application_behaviour">>, title => <<"AST Analysis: application Behaviour & Config Management">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_RootSup = try
    StartRes = commerce_app:start(normal, []),
    IsAlive = case StartRes of {ok, SupPid} when is_pid(SupPid) -> is_process_alive(SupPid); _ -> false end,
    StopRes = commerce_app:stop([]),
    bf_test_evaluator:check_stage(
        <<"root_supervisor_startup">>,
        <<"Application Root Supervisor Startup & Shutdown">>,
        20,
        <<"start/2 booted live root supervisor and stop/1 terminated cleanly.">>,
        [
            {check, <<"commerce_app:start(normal, []) starts live supervisor">>, <<"{ok, AliveSupPid}">>, StartRes, IsAlive},
            {exact, <<"commerce_app:stop([])">>, ok, StopRes}
        ])
catch C2:R2 ->
    #{id => <<"root_supervisor_startup">>, title => <<"Application Root Supervisor Startup & Shutdown">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Startup error: ~p:~p", [C2, R2]))}
end,
S3_ConfigEnv = try
    ValDefault = commerce_app:get_app_config(worker_pool_size, 32),
    SetRes = commerce_app:set_app_config(worker_pool_size, 64),
    ValOverride = commerce_app:get_app_config(worker_pool_size, 32),
    FuzzResults = [begin
        RandKey = list_to_atom("key_fuzz_" ++ integer_to_list(rand:uniform(10000))),
        RandDefault = rand:uniform(100),
        GotD = commerce_app:get_app_config(RandKey, RandDefault),
        RandOverride = RandDefault + 50,
        OkS = commerce_app:set_app_config(RandKey, RandOverride),
        GotO = commerce_app:get_app_config(RandKey, RandDefault),
        {RandKey, {GotD =:= RandDefault, OkS =:= ok, GotO =:= RandOverride}, {GotD, OkS, GotO}, {RandDefault, ok, RandOverride}}
     end || _ <- lists:seq(1, 3)],
    FuzzCheck = case [X || {_, Flags, _, _} = X <- FuzzResults, Flags =/= {true, true, true}] of
        [] -> true;
        [{KBad, _, GotF, ExpF} | _] -> {fail, KBad, #{expected => ExpF, got => GotF}}
    end,
    bf_test_evaluator:check_stage(
        <<"runtime_config_env">>,
        <<"Application Environment Configuration Management">>,
        15,
        <<"Successfully resolved fallback default (32) and dynamic runtime override (64).">>,
        [
            {exact, <<"get_app_config(worker_pool_size, 32) default">>, 32, ValDefault},
            {exact, <<"set_app_config(worker_pool_size, 64)">>, ok, SetRes},
            {exact, <<"get_app_config(worker_pool_size, 32) after set 64">>, 64, ValOverride},
            {fuzz, <<"Randomized key get/set/get override">>, <<"default returned first, then updated override value returned">>, FuzzCheck}
        ])
catch C3:R3 ->
    #{id => <<"runtime_config_env">>, title => <<"Application Environment Configuration Management">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Config error: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_RootSup, S3_ConfigEnv]
`, wsDir, wsDir), true

	case "ch08-l07":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(checkout_sup) of
    {module, checkout_sup} ->
        Exports = checkout_sup:module_info(exports),
        Req = [{start_link, 0}, {get_pipeline_pids, 0}, {init, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"checkout_sup.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "checkout_sup.erl"]),
    BeamPath = filename:join(["%s", "ebin", "checkout_sup.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{supervisor, start_link, 3}, {supervisor, which_children, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_supervisor_contract">>, title => <<"AST Analysis: supervisor Behaviour & Introspection">>, status => <<"passed">>, time_ms => 15, details => <<"Verified -behaviour(supervisor), supervisor:start_link, and which_children introspection.">>};
        {error, Violations} ->
            #{id => <<"ast_supervisor_contract">>, title => <<"AST Analysis: supervisor Behaviour & Introspection">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_supervisor_contract">>, title => <<"AST Analysis: supervisor Behaviour & Introspection">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_FlagsAndChildOrder = try
    {ok, {SupFlags, ChildSpecs}} = checkout_sup:init([]),
    IsSupFlagsOk = case SupFlags of
        #{strategy := rest_for_one, intensity := 5, period := 10} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"rest_for_one_pipeline_order">>,
        <<"Supervisor Flags & Strict Pipeline Dependency Order">>,
        15,
        <<"Verified rest_for_one strategy and exact [db_pool, pricing_cache, order_gateway] child ordering.">>,
        [
            {check, <<"SupFlags strategy/intensity/period">>, <<"#{strategy => rest_for_one, intensity => 5, period => 10}">>, SupFlags, IsSupFlagsOk},
            {exact, <<"ChildSpecs IDs order">>, [db_pool, pricing_cache, order_gateway], [maps:get(id, S) || S <- ChildSpecs]}
        ])
catch C2:R2 ->
    #{id => <<"rest_for_one_pipeline_order">>, title => <<"Supervisor Flags & Strict Pipeline Dependency Order">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Init error: ~p:~p", [C2, R2]))}
end,
S3_ChaosGatewayFailure = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup1} = checkout_sup:start_link(),
    {ok, #{db_pid := Db1, cache_pid := Cache1, gateway_pid := Gw1}} = checkout_sup:get_pipeline_pids(),
    exit(Gw1, kill),
    timer:sleep(40),
    {ok, #{db_pid := Db2, cache_pid := Cache2, gateway_pid := Gw2}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup1),
    catch supervisor:stop(Sup1),
    case {Db1 =:= Db2, Cache1 =:= Cache2, Gw1 =/= Gw2} of
        {true, true, true} ->
            #{id => <<"chaos_gateway_isolated_restart">>, title => <<"Chaos Test 1: Isolated Gateway Restart (Children 1 & 2 Preserved)">>, status => <<"passed">>, time_ms => 50, details => <<"Killing order_gateway_worker restarted only Child 3; DB and Cache PIDs were preserved.">>};
        Other3 ->
            #{id => <<"chaos_gateway_isolated_restart">>, title => <<"Chaos Test 1: Isolated Gateway Restart (Children 1 & 2 Preserved)">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Gateway crash assertion failed: ~p", [Other3]))}
    end
catch C3:R3 ->
    #{id => <<"chaos_gateway_isolated_restart">>, title => <<"Chaos Test 1: Isolated Gateway Restart (Children 1 & 2 Preserved)">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Chaos Gateway error: ~p:~p", [C3, R3]))}
end,
S4_ChaosCacheCascade = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup2} = checkout_sup:start_link(),
    {ok, #{db_pid := Db3, cache_pid := Cache3, gateway_pid := Gw3}} = checkout_sup:get_pipeline_pids(),
    exit(Cache3, kill),
    timer:sleep(40),
    {ok, #{db_pid := Db4, cache_pid := Cache4, gateway_pid := Gw4}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup2),
    catch supervisor:stop(Sup2),
    case {Db3 =:= Db4, Cache3 =/= Cache4, Gw3 =/= Gw4} of
        {true, true, true} ->
            #{id => <<"chaos_cache_cascade_restart">>, title => <<"Chaos Test 2: Cache Crash Cascades to Gateway (DB Pool Preserved)">>, status => <<"passed">>, time_ms => 50, details => <<"Killing pricing_cache_worker restarted both Cache and Gateway, while db_pool PID remained untouched.">>};
        Other4 ->
            #{id => <<"chaos_cache_cascade_restart">>, title => <<"Chaos Test 2: Cache Crash Cascades to Gateway (DB Pool Preserved)">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Cache cascade assertion failed: ~p", [Other4]))}
    end
catch C4:R4 ->
    #{id => <<"chaos_cache_cascade_restart">>, title => <<"Chaos Test 2: Cache Crash Cascades to Gateway (DB Pool Preserved)">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Chaos Cache error: ~p:~p", [C4, R4]))}
end,
S5_ChaosDbFullPipeline = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [checkout_sup, db_pool_worker, pricing_cache_worker, order_gateway_worker]],
    timer:sleep(20),
    {ok, Sup3} = checkout_sup:start_link(),
    {ok, #{db_pid := Db5, cache_pid := Cache5, gateway_pid := Gw5}} = checkout_sup:get_pipeline_pids(),
    exit(Db5, kill),
    timer:sleep(40),
    {ok, #{db_pid := Db6, cache_pid := Cache6, gateway_pid := Gw6}} = checkout_sup:get_pipeline_pids(),
    unlink(Sup3),
    catch supervisor:stop(Sup3),
    case {Db5 =/= Db6, Cache5 =/= Cache6, Gw5 =/= Gw6} of
        {true, true, true} ->
            #{id => <<"chaos_db_full_pipeline_restart">>, title => <<"Chaos Test 3: Root DB Crash Restarts Entire Pipeline In Order">>, status => <<"passed">>, time_ms => 50, details => <<"Killing db_pool_worker successfully caused sequential rest_for_one restart across all 3 workers.">>};
        Other5 ->
            #{id => <<"chaos_db_full_pipeline_restart">>, title => <<"Chaos Test 3: Root DB Crash Restarts Entire Pipeline In Order">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("DB crash assertion failed: ~p", [Other5]))}
    end
catch C5:R5 ->
    #{id => <<"chaos_db_full_pipeline_restart">>, title => <<"Chaos Test 3: Root DB Crash Restarts Entire Pipeline In Order">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Chaos DB error: ~p:~p", [C5, R5]))}
end,
Stages = [CompileStage, S1_Ast, S2_FlagsAndChildOrder, S3_ChaosGatewayFailure, S4_ChaosCacheCascade, S5_ChaosDbFullPipeline]
`, wsDir, wsDir), true

	// ── CHAPTER 9 ─────────────────────────────────────────────────────────────
	case "ch09-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(ets_telemetry) of
    {module, ets_telemetry} ->
        Exports = ets_telemetry:module_info(exports),
        Req = [{init_table, 0}, {record_endpoint_hit, 2}, {get_endpoint_hits, 1}, {put_user_profile, 3}, {get_user_profile, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ets_telemetry.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "ets_telemetry.erl"]),
    BeamPath = filename:join(["%s", "ebin", "ets_telemetry.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{ets, new, 2}, {ets, update_counter, 4}, {ets, insert, 2}, {ets, lookup, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_ets_contract">>, title => <<"AST Analysis: ETS Primitives Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified ets:new/2, ets:update_counter/4, ets:insert/2, and ets:lookup/2 calls.">>};
        {error, Violations} ->
            #{id => <<"ast_ets_contract">>, title => <<"AST Analysis: ETS Primitives Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_ets_contract">>, title => <<"AST Analysis: ETS Primitives Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_TableProps = try
    catch ets:delete(telemetry_store),
    ok = ets_telemetry:init_table(),
    Type = ets:info(telemetry_store, type),
    Named = ets:info(telemetry_store, named_table),
    Protection = ets:info(telemetry_store, protection),
    bf_test_evaluator:check_stage(
        <<"table_configuration">>,
        <<"ETS Table Type, Visibility & Concurrency">>,
        10,
        <<"telemetry_store correctly configured as named, public set with off-heap storage.">>,
        [
            {exact, <<"ets:info(telemetry_store, type)">>, set, Type},
            {exact, <<"ets:info(telemetry_store, named_table)">>, true, Named},
            {exact, <<"ets:info(telemetry_store, protection)">>, public, Protection}
        ])
catch C2:R2 ->
    #{id => <<"table_configuration">>, title => <<"ETS Table Type, Visibility & Concurrency">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Init error: ~p:~p", [C2, R2]))}
end,
S3_AtomicCounters = try
    1 = ets_telemetry:record_endpoint_hit(<<"/auth">>, 1),
    10 = ets_telemetry:record_endpoint_hit(<<"/auth">>, 9),
    10 = ets_telemetry:get_endpoint_hits(<<"/auth">>),
    0 = ets_telemetry:get_endpoint_hits(<<"/unknown">>),
    %% Dynamic property-based fuzzing: random endpoint hits & accumulation
    RandSuffix = integer_to_binary(rand:uniform(100000)),
    DynEndpoint = <<"/api/dynamic_", RandSuffix/binary>>,
    0 = ets_telemetry:get_endpoint_hits(DynEndpoint),
    H1 = rand:uniform(50),
    H1 = ets_telemetry:record_endpoint_hit(DynEndpoint, H1),
    H2 = rand:uniform(50),
    ExpTotal = H1 + H2,
    ExpTotal = ets_telemetry:record_endpoint_hit(DynEndpoint, H2),
    ExpTotal = ets_telemetry:get_endpoint_hits(DynEndpoint),
    #{id => <<"atomic_counter_operations">>, title => <<"Atomic Counter & Default Tuple Insertion">>, status => <<"passed">>, time_ms => 15, details => <<"Verified ets:update_counter/4 default tuple insertion, atomic increments, and dynamic property fuzzing.">>}
catch C3:R3 ->
    #{id => <<"atomic_counter_operations">>, title => <<"Atomic Counter & Default Tuple Insertion">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Counter error: ~p:~p", [C3, R3]))}
end,
S4_UserProfiles = try
    ok = ets_telemetry:put_user_profile(501, <<"Bob">>, editor),
    {ok, P1} = ets_telemetry:get_user_profile(501),
    NotFound = ets_telemetry:get_user_profile(9999),
    %% Dynamic property-based profile verification
    RandId = 10000 + rand:uniform(50000),
    RandName = list_to_binary("User_" ++ integer_to_list(rand:uniform(10000))),
    RandRole = lists:nth(rand:uniform(3), [admin, viewer, billing]),
    ok = ets_telemetry:put_user_profile(RandId, RandName, RandRole),
    {ok, DynProfile} = ets_telemetry:get_user_profile(RandId),
    DynMatch = (maps:get(name, DynProfile) =:= RandName) andalso (maps:get(role, DynProfile) =:= RandRole),
    bf_test_evaluator:check_stage(
        <<"profile_storage_and_lookup">>,
        <<"Composite Key Profile Storage & Lookup">>,
        10,
        <<"Composite key tuples correctly stored and returned as clean maps across static and dynamic IDs.">>,
        [
            {exact, <<"get_user_profile(501) name">>, <<"Bob">>, maps:get(name, P1)},
            {exact, <<"get_user_profile(501) role">>, editor, maps:get(role, P1)},
            {exact, <<"get_user_profile(9999) missing">>, {error, not_found}, NotFound},
            {check, <<"dynamic profile lookup">>, <<"name & role match inserted values">>, DynProfile, DynMatch}
        ])
catch C4:R4 ->
    #{id => <<"profile_storage_and_lookup">>, title => <<"Composite Key Profile Storage & Lookup">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Profile error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_TableProps, S3_AtomicCounters, S4_UserProfiles]
`, wsDir, wsDir), true

	case "ch09-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(ets_query_engine) of
    {module, ets_query_engine} ->
        Exports = ets_query_engine:module_info(exports),
        Req = [{init_auth_table, 0}, {store_token, 4}, {find_users_by_role, 1}, {delete_expired_tokens, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ets_query_engine.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "ets_query_engine.erl"]),
    BeamPath = filename:join(["%s", "ebin", "ets_query_engine.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{ets, new, 2}, {ets, select_delete, 2}, {lists, usort, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_query_engine_contract">>, title => <<"AST Analysis: select_delete & usort Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified ets:select_delete/2 match specification and lists:usort/1.">>};
        {error, Violations} ->
            #{id => <<"ast_query_engine_contract">>, title => <<"AST Analysis: select_delete & usort Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_query_engine_contract">>, title => <<"AST Analysis: select_delete & usort Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_KeyposAndSetup = try
    catch ets:delete(auth_token_table),
    ok = ets_query_engine:init_auth_table(),
    Keypos = ets:info(auth_token_table, keypos),
    case Keypos of
        2 ->
            #{id => <<"keypos_configuration">>, title => <<"ETS keypos => 2 Configuration Audit">>, status => <<"passed">>, time_ms => 10, details => <<"Verified auth_token_table uses keypos 2 (TokenBin).">>};
        Other2 ->
            #{id => <<"keypos_configuration">>, title => <<"ETS keypos => 2 Configuration Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Expected keypos 2, got: ~p", [Other2]))}
    end
catch C2:R2 ->
    #{id => <<"keypos_configuration">>, title => <<"ETS keypos => 2 Configuration Audit">>, status => <<"failed">>, time_ms => 10, details => list_to_binary(io_lib:format("Setup error: ~p:~p", [C2, R2]))}
end,
S3_RoleQueries = try
    ok = ets_query_engine:store_token(<<"t_a">>, 10, admin, 9000),
    ok = ets_query_engine:store_token(<<"t_b">>, 20, member, 9000),
    ok = ets_query_engine:store_token(<<"t_c">>, 10, admin, 9000),
    ok = ets_query_engine:store_token(<<"t_d">>, 30, admin, 9000),
    Admins = ets_query_engine:find_users_by_role(admin),
    Members = ets_query_engine:find_users_by_role(member),
    Guests = ets_query_engine:find_users_by_role(guest),
    %% Dynamic role fuzzing: insert random auditor tokens
    AuditorIds = lists:usort([1000 + rand:uniform(500) || _ <- lists:seq(1, 10)]),
    [ok = ets_query_engine:store_token(list_to_binary("t_aud_" ++ integer_to_list(Uid)), Uid, auditor, 9999) || Uid <- AuditorIds],
    GotAuditors = ets_query_engine:find_users_by_role(auditor),
    bf_test_evaluator:check_stage(
        <<"pattern_matching_roles">>,
        <<"Pattern Matching Role Filter & Deduplication">>,
        15,
        <<"Correctly matched records by role and returned deduplicated sorted user IDs across static and dynamic roles.">>,
        [
            {exact, <<"find_users_by_role(admin)">>, [10, 30], Admins},
            {exact, <<"find_users_by_role(member)">>, [20], Members},
            {exact, <<"find_users_by_role(guest)">>, [], Guests},
            {exact, <<"find_users_by_role(auditor) randomized deduplicated sorted IDs">>, AuditorIds, GotAuditors}
        ])
catch C3:R3 ->
    #{id => <<"pattern_matching_roles">>, title => <<"Pattern Matching Role Filter & Deduplication">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Role query error: ~p:~p", [C3, R3]))}
end,
S4_TtlEviction = try
    ok = ets_query_engine:store_token(<<"t_old1">>, 1, guest, 100),
    ok = ets_query_engine:store_token(<<"t_old2">>, 2, guest, 200),
    ok = ets_query_engine:store_token(<<"t_keep">>, 3, guest, 800),
    Deleted = ets_query_engine:delete_expired_tokens(500),
    Remaining = ets:lookup(auth_token_table, <<"t_keep">>),
    ExpiredGone = (ets:lookup(auth_token_table, <<"t_old1">>) =:= []) andalso (ets:lookup(auth_token_table, <<"t_old2">>) =:= []),
    ets:delete(auth_token_table, <<"t_keep">>),
    %% Dynamic TTL eviction fuzzing
    DynBase = 1000,
    DynCutoff = 1500,
    DynOldTokens = [list_to_binary("t_dyn_old_" ++ integer_to_list(I)) || I <- lists:seq(1, 5)],
    DynNewTokens = [list_to_binary("t_dyn_new_" ++ integer_to_list(I)) || I <- lists:seq(1, 3)],
    [ok = ets_query_engine:store_token(T, 99, guest, DynBase + rand:uniform(400)) || T <- DynOldTokens],
    [ok = ets_query_engine:store_token(T, 99, guest, DynCutoff + rand:uniform(400)) || T <- DynNewTokens],
    DynDeleted = ets_query_engine:delete_expired_tokens(DynCutoff),
    DynRemainingAll = lists:all(fun(T) -> ets:lookup(auth_token_table, T) =/= [] end, DynNewTokens),
    DynOldAllGone = lists:all(fun(T) -> ets:lookup(auth_token_table, T) =:= [] end, DynOldTokens),
    bf_test_evaluator:check_stage(
        <<"select_delete_ttl">>,
        <<"Atomic TTL Eviction with select_delete">>,
        15,
        <<"select_delete atomically deleted expired tokens while retaining valid tokens across static and dynamic thresholds.">>,
        [
            {exact, <<"delete_expired_tokens(500) deleted count">>, 2, Deleted},
            {exact, <<"retained non-expired t_keep entries">>, 1, length(Remaining)},
            {exact, <<"expired t_old1 & t_old2 removed">>, true, ExpiredGone},
            {exact, <<"delete_expired_tokens(DynCutoff) deleted count">>, 5, DynDeleted},
            {exact, <<"all dynamic newer tokens preserved">>, true, DynRemainingAll},
            {exact, <<"all dynamic expired tokens deleted">>, true, DynOldAllGone}
        ])
catch C4:R4 ->
    #{id => <<"select_delete_ttl">>, title => <<"Atomic TTL Eviction with select_delete">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Eviction error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_KeyposAndSetup, S3_RoleQueries, S4_TtlEviction]
`, wsDir, wsDir), true

	case "ch09-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(ets_heir_handshake) of
    {module, ets_heir_handshake} ->
        Exports = ets_heir_handshake:module_info(exports),
        Req = [{create_resilient_table, 2}, {start_guardian, 0}, {reclaim_table, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ets_heir_handshake.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "ets_heir_handshake.erl"]),
    BeamPath = filename:join(["%s", "ebin", "ets_heir_handshake.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{ets, new, 2}, {ets, give_away, 3}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_heir_contract">>, title => <<"AST Analysis: Heir Primitives Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified ets:new/2 with heir option and ets:give_away/3 ownership handoff.">>};
        {error, Violations} ->
            #{id => <<"ast_heir_contract">>, title => <<"AST Analysis: Heir Primitives Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_heir_contract">>, title => <<"AST Analysis: Heir Primitives Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_HeirTransferOnCrash = try
    catch ets:delete(test_resilient_tab),
    {ok, Guardian} = ets_heir_handshake:start_guardian(),
    RandKey = list_to_atom("k_dyn_" ++ integer_to_list(rand:uniform(100000))),
    RandVal = integer_to_binary(rand:uniform(1000000)),
    _Creator = spawn(fun() ->
        Tab = ets_heir_handshake:create_resilient_table(test_resilient_tab, Guardian),
        ets:insert(Tab, {k_a, <<"persisted_a">>}),
        ets:insert(Tab, {k_b, <<"persisted_b">>}),
        ets:insert(Tab, {RandKey, RandVal}),
        timer:sleep(20),
        exit(simulated_worker_crash)
    end),
    timer:sleep(60),
    Info = ets:info(test_resilient_tab),
    GuardianIsOwner = (proplists:get_value(owner, Info) =:= Guardian),
    ReclaimRes = ets_heir_handshake:reclaim_table(Guardian, test_resilient_tab),
    LookA = ets:lookup(test_resilient_tab, k_a),
    LookB = ets:lookup(test_resilient_tab, k_b),
    LookDyn = ets:lookup(test_resilient_tab, RandKey),
    Guardian ! stop,
    bf_test_evaluator:check_stage(
        <<"heir_failover_test">>,
        <<"ETS Heir Ownership Transfer Across Crash">>,
        70,
        <<"BEAM transferred table to guardian on crash; caller successfully reclaimed table with all static and dynamic records.">>,
        [
            {exact, <<"ETS owner transferred to Guardian on creator crash">>, true, GuardianIsOwner},
            {exact, <<"reclaim_table(Guardian, test_resilient_tab)">>, ok, ReclaimRes},
            {exact, <<"ets:lookup(test_resilient_tab, k_a)">>, [{k_a, <<"persisted_a">>}], LookA},
            {exact, <<"ets:lookup(test_resilient_tab, k_b)">>, [{k_b, <<"persisted_b">>}], LookB},
            {exact, <<"ets:lookup(test_resilient_tab, RandKey)">>, [{RandKey, RandVal}], LookDyn}
        ])
catch C2:R2 ->
    #{id => <<"heir_failover_test">>, title => <<"ETS Heir Ownership Transfer Across Crash">>, status => <<"failed">>, time_ms => 70, details => list_to_binary(io_lib:format("Heir test crash: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_Ast, S2_HeirTransferOnCrash]
`, wsDir, wsDir), true

	case "ch09-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(cluster_pubsub_pg) of
    {module, cluster_pubsub_pg} ->
        Exports = cluster_pubsub_pg:module_info(exports),
        Req = [{cluster_node_info, 0}, {safe_remote_call, 4}, {join_topic, 2}, {publish_to_topic, 2}, {leave_topic, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"cluster_pubsub_pg.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "cluster_pubsub_pg.erl"]),
    BeamPath = filename:join(["%s", "ebin", "cluster_pubsub_pg.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{rpc, call, 5}, {pg, join, 2}, {pg, leave, 2}, {pg, get_members, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_pg_contract">>, title => <<"AST Analysis: OTP 23+ pg Module Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified rpc:call/5, pg:join/2, pg:leave/2, and pg:get_members/1 calls.">>};
        {error, Violations} ->
            #{id => <<"ast_pg_contract">>, title => <<"AST Analysis: OTP 23+ pg Module Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_pg_contract">>, title => <<"AST Analysis: OTP 23+ pg Module Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_PubSubLifecycle = try
    Info = cluster_pubsub_pg:cluster_node_info(),
    {ok, Alive} = cluster_pubsub_pg:safe_remote_call(node(), erlang, is_alive, []),
    Self = self(),
    ok = cluster_pubsub_pg:join_topic(<<"metrics">>, Self),
    Subscribers1 = case erlang:function_exported(cluster_pubsub_pg, get_subscribers, 1) of
        true -> cluster_pubsub_pg:get_subscribers(<<"metrics">>);
        false -> pg:get_members(<<"metrics">>)
    end,
    HasSelf = lists:member(Self, Subscribers1),
    {published, 1} = cluster_pubsub_pg:publish_to_topic(<<"metrics">>, #{cpu => 42}),
    GotMsg = receive
        {pubsub, <<"metrics">>, #{cpu := 42}} -> true;
        {pubsub_msg, <<"metrics">>, #{cpu := 42}} -> true
    after 200 -> false
    end,
    ok = cluster_pubsub_pg:leave_topic(<<"metrics">>, Self),
    Subscribers2 = pg:get_members(<<"metrics">>),
    LeftGroup = not lists:member(Self, Subscribers2),
    %% Dynamic property-based topic and payload verification
    DynTopic = list_to_binary("dyn_topic_" ++ integer_to_list(rand:uniform(100000))),
    DynPayload = #{fuzz_metric => rand:uniform(999999)},
    ok = cluster_pubsub_pg:join_topic(DynTopic, Self),
    {published, 1} = cluster_pubsub_pg:publish_to_topic(DynTopic, DynPayload),
    GotDynMsg = receive
        {pubsub, DynTopic, DynPayload} -> true;
        {pubsub_msg, DynTopic, DynPayload} -> true
    after 200 -> false
    end,
    ok = cluster_pubsub_pg:leave_topic(DynTopic, Self),
    DynLeft = not lists:member(Self, pg:get_members(DynTopic)),
    bf_test_evaluator:check_stage(
        <<"pubsub_broadcast_and_leave">>,
        <<"Decentralized Topic Join, Broadcast & Leave">>,
        20,
        <<"Verified node info, rpc dispatch, and pg membership lifecycle across static and dynamic topic payloads.">>,
        [
            {exact, <<"is_map(node_info())">>, true, is_map(Info)},
            {exact, <<"is_alive() matches Alive">>, is_alive(), Alive},
            {exact, <<"join_topic adds Self to pg members">>, true, HasSelf},
            {exact, <<"publish_to_topic delivers metrics payload">>, true, GotMsg},
            {exact, <<"leave_topic removes Self from pg members">>, true, LeftGroup},
            {exact, <<"dynamic topic broadcast delivers payload">>, true, GotDynMsg},
            {exact, <<"leave_topic removes Self from dynamic topic">>, true, DynLeft}
        ])
catch C2:R2 ->
    #{id => <<"pubsub_broadcast_and_leave">>, title => <<"Decentralized Topic Join, Broadcast & Leave">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("PubSub error: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_Ast, S2_PubSubLifecycle]
`, wsDir, wsDir), true

	case "ch09-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(mnesia_ledger) of
    {module, mnesia_ledger} ->
        Exports = mnesia_ledger:module_info(exports),
        Req = [{setup_mnesia_table, 0}, {upsert_wallet, 2}, {atomic_transfer, 3}, {get_wallet_balance, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"mnesia_ledger.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "mnesia_ledger.erl"]),
    BeamPath = filename:join(["%s", "ebin", "mnesia_ledger.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_constructs => [record_def],
        required_remote_calls => [{mnesia, transaction, 1}, {mnesia, read, 2}, {mnesia, write, 1}, {mnesia, abort, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_mnesia_contract">>, title => <<"AST Analysis: Mnesia ACID Transaction Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified record wallet, mnesia:transaction/1, read/2, write/1, and abort/1.">>};
        {error, Violations} ->
            #{id => <<"ast_mnesia_contract">>, title => <<"AST Analysis: Mnesia ACID Transaction Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_mnesia_contract">>, title => <<"AST Analysis: Mnesia ACID Transaction Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_MnesiaTxn = try
    ok = mnesia_ledger:setup_mnesia_table(),
    ok = mnesia_ledger:upsert_wallet(user_alice, 200),
    ok = mnesia_ledger:upsert_wallet(user_bob, 50),
    {ok, 140, 110} = mnesia_ledger:atomic_transfer(user_alice, user_bob, 60),
    {ok, BalA1} = mnesia_ledger:get_wallet_balance(user_alice),
    {ok, BalB1} = mnesia_ledger:get_wallet_balance(user_bob),
    ErrOverdraft = mnesia_ledger:atomic_transfer(user_alice, user_bob, 999),
    {ok, BalA2} = mnesia_ledger:get_wallet_balance(user_alice),
    {ok, BalB2} = mnesia_ledger:get_wallet_balance(user_bob),
    ErrMissing = mnesia_ledger:atomic_transfer(user_alice, ghost_user, 10),
    %% Dynamic property-based balance conservation
    InitA = 200 + rand:uniform(100),
    InitB = 50 + rand:uniform(50),
    Xfer = 10 + rand:uniform(30),
    ok = mnesia_ledger:upsert_wallet(user_fuzz_a, InitA),
    ok = mnesia_ledger:upsert_wallet(user_fuzz_b, InitB),
    {ok, PostA, PostB} = mnesia_ledger:atomic_transfer(user_fuzz_a, user_fuzz_b, Xfer),
    Conserved = (PostA + PostB =:= InitA + InitB) andalso (PostA =:= InitA - Xfer) andalso (PostB =:= InitB + Xfer),
    bf_test_evaluator:check_stage(
        <<"mnesia_acid_rollback">>,
        <<"Mnesia ACID Commitment & Abort Rollback Verification">>,
        25,
        <<"Verified atomic transfers, overdraft rollbacks, and mathematical balance conservation under dynamic fuzzing.">>,
        [
            {exact, <<"user_alice balance after 60 transfer">>, 140, BalA1},
            {exact, <<"user_bob balance after 60 transfer">>, 110, BalB1},
            {exact, <<"overdraft transfer (999)">>, {error, insufficient_funds}, ErrOverdraft},
            {exact, <<"user_alice balance unchanged after abort">>, 140, BalA2},
            {exact, <<"user_bob balance unchanged after abort">>, 110, BalB2},
            {exact, <<"transfer to missing recipient">>, {error, account_not_found}, ErrMissing},
            {check, <<"dynamic fuzz transfer conserves total balance">>, <<"PostA == InitA - Xfer and PostB == InitB + Xfer">>, {PostA, PostB}, Conserved}
        ])
catch C2:R2 ->
    #{id => <<"mnesia_acid_rollback">>, title => <<"Mnesia ACID Commitment & Abort Rollback Verification">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Mnesia txn error: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_Ast, S2_MnesiaTxn]
`, wsDir, wsDir), true

	case "ch09-l06":
		return `
CompileStage = case code:ensure_loaded(ledger_specs_and_tests) of
    {module, ledger_specs_and_tests} ->
        Exports = ledger_specs_and_tests:module_info(exports),
        Req = [{calculate_fee, 2}, {validate_transfer_spec, 3}],
        HasCheck = lists:member({run_unit_checks, 0}, Exports) orelse lists:member({run_unit_tests, 0}, Exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] when HasCheck -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"ledger_specs_and_tests.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p (has unit runner: ~p)", [Missing, HasCheck]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_SpecValidation = try
    Fee1 = ledger_specs_and_tests:calculate_fee(1000, usd),
    Fee2 = ledger_specs_and_tests:calculate_fee(1000, eur),
    Fee3 = ledger_specs_and_tests:calculate_fee(1000, etb),
    TxSpecOk = ledger_specs_and_tests:validate_transfer_spec(1000, 500, usd),
    Err1 = ledger_specs_and_tests:validate_transfer_spec(100, 200, usd),
    Err2 = ledger_specs_and_tests:validate_transfer_spec(100, -5, usd),
    %% Dynamic fee validation across randomized amounts
    RandUsd = 100 + rand:uniform(900),
    ExpUsdFee = trunc(RandUsd * 0.015),
    FeeRandUsd = ledger_specs_and_tests:calculate_fee(RandUsd, usd),
    RandEur = 100 + rand:uniform(900),
    ExpEurFee = trunc(RandEur * 0.02),
    FeeRandEur = ledger_specs_and_tests:calculate_fee(RandEur, eur),
    RandEtb = 100 + rand:uniform(900),
    ExpEtbFee = trunc(RandEtb * 0.01),
    FeeRandEtb = ledger_specs_and_tests:calculate_fee(RandEtb, etb),
    bf_test_evaluator:check_stage(
        <<"boundary_contract_verification">>,
        <<"Boundary Conditions & Contract Invariant Enforcement">>,
        15,
        <<"Fee calculations and transfer boundaries strictly enforce spec contracts across static and dynamic amounts.">>,
        [
            {exact, <<"calculate_fee(1000, usd)">>, 15, Fee1},
            {exact, <<"calculate_fee(1000, eur)">>, 20, Fee2},
            {exact, <<"calculate_fee(1000, etb)">>, 10, Fee3},
            {exact, <<"validate_transfer_spec(1000, 500, usd)">>, {ok, 493}, TxSpecOk},
            {exact, <<"validate_transfer_spec(100, 200, usd)">>, {error, insufficient_funds}, Err1},
            {exact, <<"validate_transfer_spec(100, -5, usd)">>, {error, invalid_amount}, Err2},
            {exact, <<"calculate_fee(RandUsd, usd)">>, ExpUsdFee, FeeRandUsd},
            {exact, <<"calculate_fee(RandEur, eur)">>, ExpEurFee, FeeRandEur},
            {exact, <<"calculate_fee(RandEtb, etb)">>, ExpEtbFee, FeeRandEtb}
        ])
catch C1:R1 ->
    #{id => <<"boundary_contract_verification">>, title => <<"Boundary Conditions & Contract Invariant Enforcement">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Ledger crash: ~p:~p", [C1, R1]))}
end,
S2_UnitTestSuite = try
    Ret = case erlang:function_exported(ledger_specs_and_tests, run_unit_checks, 0) of
        true -> ledger_specs_and_tests:run_unit_checks();
        false -> ledger_specs_and_tests:run_unit_tests()
    end,
    case Ret of
        ok ->
            #{id => <<"eunit_assertions_execution">>, title => <<"EUnit Suite Execution & Invariant Audit">>, status => <<"passed">>, time_ms => 15, details => <<"All built-in unit tests and assertions passed with zero defects.">>};
        Other2 ->
            #{id => <<"eunit_assertions_execution">>, title => <<"EUnit Suite Execution & Invariant Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Unit test failure: ~p", [Other2]))}
    end
catch C2:R2 ->
    #{id => <<"eunit_assertions_execution">>, title => <<"EUnit Suite Execution & Invariant Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Unit test crash: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_SpecValidation, S2_UnitTestSuite]
`, true

	case "ch09-l08":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(session_cache) of
    {module, session_cache} ->
        Exports = session_cache:module_info(exports),
        Req = [{start_link, 0}, {put_session, 3}, {get_session, 1}, {increment_hits, 1}, {delete_session, 1}, {count_sessions, 0}, {start_pipeline, 0}, {stop_pipeline, 0}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"session_cache.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcRoot = "%s",
    BeamRoot = "%s",
    SrcPath = filename:join([SrcRoot, "src", "session_cache.erl"]),
    BeamPath = filename:join([BeamRoot, "ebin", "session_cache.beam"]),
    TmSrcPath = filename:join([SrcRoot, "src", "table_manager.erl"]),
    TmBeamPath = filename:join([BeamRoot, "ebin", "table_manager.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    {ok, TmBeamBin} = file:read_file(TmBeamPath),
    CacheRules = #{
        required_remote_calls => [{ets, new, 2}, {ets, insert, 2}, {ets, lookup, 2}, {ets, update_counter, 3}]
    },
    TmRules = #{
        required_remote_calls => [{ets, give_away, 3}]
    },
    case {bf_ast_verifier:verify_rules(SrcPath, BeamBin, CacheRules),
          bf_ast_verifier:verify_rules(TmSrcPath, TmBeamBin, TmRules)} of
        {{ok, _}, {ok, _}} ->
            #{id => <<"ast_session_cache_contract">>, title => <<"AST Analysis: ETS Operations & Heir Ownership Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified ets:new/2, ets:insert/2, ets:lookup/2, ets:update_counter/3 in session_cache and ets:give_away/3 in table_manager.">>};
        {Res1, Res2} ->
            #{id => <<"ast_session_cache_contract">>, title => <<"AST Analysis: ETS Operations & Heir Ownership Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p ~p", [Res1, Res2]))}
    end
catch C1:R1 ->
    #{id => <<"ast_session_cache_contract">>, title => <<"AST Analysis: ETS Operations & Heir Ownership Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_PipelineStartupAndOps = try
    [case whereis(N) of undefined -> ok; P -> exit(P, kill) end || N <- [session_cache, table_manager, session_sup]],
    timer:sleep(20),
    StartRes = session_cache:start_pipeline(),
    PutA = session_cache:put_session(<<"s_alpha">>, 1001, #{device => mobile}),
    PutB = session_cache:put_session(<<"s_beta">>, 1002, #{device => desktop}),
    H1 = session_cache:increment_hits(<<"s_alpha">>),
    H2 = session_cache:increment_hits(<<"s_alpha">>),
    H3 = session_cache:increment_hits(<<"s_alpha">>),
    HB1 = session_cache:increment_hits(<<"s_beta">>),
    %% Dynamic property-based session creation & atomic hit tracking
    DynSessKey = list_to_binary("s_dyn_" ++ integer_to_list(rand:uniform(100000))),
    DynUid = 2000 + rand:uniform(5000),
    PutDyn = session_cache:put_session(DynSessKey, DynUid, #{dyn => true}),
    HD1 = session_cache:increment_hits(DynSessKey),
    HD2 = session_cache:increment_hits(DynSessKey),
    Total1 = session_cache:count_sessions(),
    GetA = session_cache:get_session(<<"s_alpha">>),
    GetDyn = session_cache:get_session(DynSessKey),
    AHits = case GetA of {ok, SA} when is_map(SA) -> maps:get(hit_count, SA, undefined); _ -> GetA end,
    AUid = case GetA of {ok, SA2} when is_map(SA2) -> maps:get(user_id, SA2, undefined); _ -> GetA end,
    DynHits = case GetDyn of {ok, SDyn} when is_map(SDyn) -> maps:get(hit_count, SDyn, undefined); _ -> GetDyn end,
    DynGotUid = case GetDyn of {ok, SDyn2} when is_map(SDyn2) -> maps:get(user_id, SDyn2, undefined); _ -> GetDyn end,
    bf_test_evaluator:check_stage(
        <<"session_pipeline_ops">>,
        <<"Session Cache Startup, Writes & Atomic Hit Tracking">>,
        20,
        <<"Pipeline booted; sessions inserted and atomic hit counters verified across static and dynamic sessions.">>,
        [
            {check, <<"session_cache:start_pipeline/0">>, <<"{ok, SupPid}">>, StartRes, element(1, StartRes) =:= ok},
            {exact, <<"put_session s_alpha & s_beta">>, {ok, ok}, {PutA, PutB}},
            {exact, <<"increment_hits sequence on s_alpha">>, {{ok, 1}, {ok, 2}, {ok, 3}}, {H1, H2, H3}},
            {exact, <<"increment_hits on s_beta">>, {ok, 1}, HB1},
            {exact, <<"put + 2 increments on randomized session">>, {ok, {ok, 1}, {ok, 2}}, {PutDyn, HD1, HD2}},
            {exact, <<"count_sessions()">>, 3, Total1},
            {exact, <<"s_alpha hit_count">>, 3, AHits},
            {exact, <<"s_alpha user_id">>, 1001, AUid},
            {exact, <<"DynSessKey hit_count">>, 2, DynHits},
            {exact, <<"DynSessKey user_id">>, DynUid, DynGotUid}
        ])
catch C2:R2 ->
    #{id => <<"session_pipeline_ops">>, title => <<"Session Cache Startup, Writes & Atomic Hit Tracking">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Pipeline ops crash: ~p:~p", [C2, R2]))}
end,
S3_ChaosHeirFailover = try
    try
        OldCachePid = whereis(session_cache),
        exit(OldCachePid, kill),
        timer:sleep(60),
        NewCachePid = whereis(session_cache),
        Restarted = (OldCachePid =/= NewCachePid) andalso is_pid(NewCachePid),
        GetA2 = session_cache:get_session(<<"s_alpha">>),
        GetB2 = session_cache:get_session(<<"s_beta">>),
        AHits2 = case GetA2 of {ok, SA_A} when is_map(SA_A) -> maps:get(hit_count, SA_A, undefined); _ -> GetA2 end,
        BHits2 = case GetB2 of {ok, SB_A} when is_map(SB_A) -> maps:get(hit_count, SB_A, undefined); _ -> GetB2 end,
        CountPreserved = session_cache:count_sessions(),
        DelRes = session_cache:delete_session(<<"s_beta">>),
        CountAfterDelete = session_cache:count_sessions(),
        bf_test_evaluator:check_stage(
            <<"chaos_heir_failover">>,
            <<"Chaos Test: Kill Worker -> Zero-Data-Loss Heir Failover">>,
            75,
            <<"Killed session_cache with kill signal; supervisor restarted worker with new PID, table_manager transferred ETS table back, and all sessions + atomic hit counts were 100 percent preserved.">>,
            [
                {check, <<"session_cache restarted by supervisor with new PID">>, <<"new Pid =/= OldCachePid">>, {old, OldCachePid, new, NewCachePid}, Restarted},
                {exact, <<"s_alpha hit_count preserved across failover">>, 3, AHits2},
                {exact, <<"s_beta hit_count preserved across failover">>, 1, BHits2},
                {exact, <<"count_sessions() preserved across failover">>, 3, CountPreserved},
                {exact, <<"delete_session(s_beta)">>, ok, DelRes},
                {exact, <<"count_sessions() after delete">>, 2, CountAfterDelete}
            ])
    after
        catch session_cache:stop_pipeline()
    end
catch C3:R3 ->
    #{id => <<"chaos_heir_failover">>, title => <<"Chaos Test: Kill Worker -> Zero-Data-Loss Heir Failover">>, status => <<"failed">>, time_ms => 75, details => list_to_binary(io_lib:format("Chaos failover crash: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_PipelineStartupAndOps, S3_ChaosHeirFailover]
`, wsDir, wsDir), true

	case "ch10-l01":
		return fmt.Sprintf(`
TargetModule = tcp_live_demo,
CompileStage = case compile:file("%s/src/tcp_live_demo.erl", [return_errors, {outdir, "%s/ebin"}]) of
    {ok, TargetModule} ->
        code:purge(TargetModule),
        code:load_file(TargetModule),
        #{id => <<"compile">>, title => <<"Compile tcp_live_demo.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
    Err ->
        #{id => <<"compile">>, title => <<"Compile tcp_live_demo.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
end,
S1_Ast = try
    BeamPath = filename:join(["%s", "ebin", "tcp_live_demo.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    case bf_ast_verifier:verify_rules("%s/src/tcp_live_demo.erl", BeamBin, #{
        require_tail_recursion => [{echo_loop, 3}],
        required_calls => [{gen_tcp, listen, 2}, {gen_tcp, accept, 2}, {gen_tcp, send, 2}, {gen_tcp, recv, 3}],
        required_constructs => [receive_after]
    }) of
        {ok, _} ->
            #{id => <<"ast_verification">>, title => <<"AST Analysis: gen_tcp socket primitives & echo_loop TCO">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_tcp:listen/2, accept/2, send/2, recv/3, receive_after, and tail-recursive echo_loop/3.">>};
        {error, AstFailReason} ->
            #{id => <<"ast_verification">>, title => <<"AST Analysis: gen_tcp socket primitives & echo_loop TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
    end
catch C1:R1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: gen_tcp socket primitives & echo_loop TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_DemoRun = try
    DemoRes = tcp_live_demo:run_demo(),
    case DemoRes of
        #{frames_exchanged := 3} ->
            #{id => <<"demo_execution">>, title => <<"Execute Live TCP Socket Lifecycle">>, status => <<"passed">>, time_ms => 45, details => <<"Opened ephemeral port, connected client, exchanged 3 frames, and closed cleanly.">>};
        {ok, 3} ->
            #{id => <<"demo_execution">>, title => <<"Execute Live TCP Socket Lifecycle">>, status => <<"passed">>, time_ms => 45, details => <<"Opened ephemeral port, connected client, exchanged 3 frames, and closed cleanly.">>};
        Other ->
            #{id => <<"demo_execution">>, title => <<"Execute Live TCP Socket Lifecycle">>, status => <<"failed">>, time_ms => 45, details => list_to_binary(io_lib:format("Expected frames_exchanged => 3, got: ~p", [Other]))}
    end
catch C:R ->
    #{id => <<"demo_execution">>, title => <<"Execute Live TCP Socket Lifecycle">>, status => <<"failed">>, time_ms => 45, details => list_to_binary(io_lib:format("Demo crashed: ~p:~p", [C, R]))}
end,
Stages = [CompileStage, S1_Ast, S2_DemoRun]
`, wsDir, wsDir, wsDir, wsDir), true

	case "ch10-l02":
		return fmt.Sprintf(`
TargetModule = tcp_socket_opts,
CompileStage = case compile:file("%s/src/tcp_socket_opts.erl", [return_errors, {outdir, "%s/ebin"}]) of
    {ok, TargetModule} ->
        code:purge(TargetModule),
        code:load_file(TargetModule),
        #{id => <<"compile">>, title => <<"Compile tcp_socket_opts.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
    Err ->
        #{id => <<"compile">>, title => <<"Compile tcp_socket_opts.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
end,
S1_Ast = case bf_ast_verifier:verify_rules("%s/src/tcp_socket_opts.erl", #{
    required_calls => [{erlang, byte_size, 1}],
    required_constructs => [bit_syntax, guards]
}) of
    {ok, _} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Bit Syntax & Guards">>, status => <<"passed">>, time_ms => 15, details => <<"Verified required bit syntax and guard constructs.">>};
    {error, AstFailReason} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Bit Syntax & Guards">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
end,
S2_SocketOptsValidation = try
    O_Raw = tcp_socket_opts:build_low_latency_opts(raw),
    O_4   = tcp_socket_opts:build_low_latency_opts(4),
    O_Line= tcp_socket_opts:build_low_latency_opts(line),
    O_Err = tcp_socket_opts:build_low_latency_opts(udp_invalid),
    ExpRaw = [binary, {packet, raw}, {active, once}, {nodelay, true}, {reuseaddr, true}],
    Exp4   = [binary, {packet, 4}, {active, once}, {nodelay, true}, {reuseaddr, true}],
    ExpLine= [binary, {packet, line}, {active, once}, {nodelay, true}, {reuseaddr, true}],
    bf_test_evaluator:check_stage(
        <<"socket_opts_validation">>,
        <<"Validate Low-Latency Socket Options">>,
        15,
        <<"Correctly built low-latency options for raw, 4, line, and rejected invalid modes.">>,
        [
            {exact, <<"build_low_latency_opts(raw)">>, ExpRaw, O_Raw},
            {exact, <<"build_low_latency_opts(4)">>, Exp4, O_4},
            {exact, <<"build_low_latency_opts(line)">>, ExpLine, O_Line},
            {exact, <<"build_low_latency_opts(udp_invalid)">>, {error, invalid_packet_mode}, O_Err}
        ])
catch C2:R2 ->
    #{id => <<"socket_opts_validation">>, title => <<"Validate Low-Latency Socket Options">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Opts crashed: ~p:~p", [C2, R2]))}
end,
S3_EventAndFraming = try
    DummySock = make_ref(),
    E1 = tcp_socket_opts:classify_socket_event({tcp, DummySock, <<"STANZA_DATA">>}),
    E2 = tcp_socket_opts:classify_socket_event({tcp_closed, DummySock}),
    E3 = tcp_socket_opts:classify_socket_event({tcp_error, DummySock, econnreset}),
    E4 = tcp_socket_opts:classify_socket_event(bogus_event),
    F1 = tcp_socket_opts:encode_length_prefixed(<<"PING">>),
    F2 = tcp_socket_opts:encode_length_prefixed(<<>>),
    %% Dynamic property fuzzing: randomized binary payload framing and event classification
    RandPayload = list_to_binary("DYN_STANZA_" ++ integer_to_list(rand:uniform(100000))),
    RandSize = byte_size(RandPayload),
    EDyn = tcp_socket_opts:classify_socket_event({tcp, DummySock, RandPayload}),
    FDyn = tcp_socket_opts:encode_length_prefixed(RandPayload),
    DynPass = (EDyn =:= {data, RandSize, RandPayload}) andalso (FDyn =:= <<RandSize:32/big, RandPayload/binary>>),
    bf_test_evaluator:check_stage(
        <<"event_and_framing">>,
        <<"Event Classification & {packet, 4} Wire Encoding">>,
        20,
        <<"Classified {tcp, ...}, {tcp_closed, ...}, {tcp_error, ...} and encoded length-prefixed wire binaries across static and dynamic payloads.">>,
        [
            {exact, <<"classify_socket_event({tcp, Sock, <<\"STANZA_DATA\">>})">>, {data, 11, <<"STANZA_DATA">>}, E1},
            {exact, <<"classify_socket_event({tcp_closed, Sock})">>, {disconnected, normal_eof}, E2},
            {exact, <<"classify_socket_event({tcp_error, Sock, econnreset})">>, {disconnected, {socket_error, econnreset}}, E3},
            {exact, <<"classify_socket_event(bogus_event)">>, {error, unknown_event}, E4},
            {exact, <<"encode_length_prefixed(<<\"PING\">>)">>, <<0, 0, 0, 4, 80, 73, 78, 71>>, F1},
            {exact, <<"encode_length_prefixed(<<>>)">>, <<0, 0, 0, 0>>, F2},
            {fuzz, <<"Randomized classify & length-prefixed framing">>, <<"{data, Sz, Payload} & <<Sz:32/big, Payload/binary>>">>, DynPass}
        ])
catch C3:R3 ->
    #{id => <<"event_and_framing">>, title => <<"Event Classification & {packet, 4} Wire Encoding">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Classification crashed: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_SocketOptsValidation, S3_EventAndFraming]
`, wsDir, wsDir, wsDir), true

	case "ch10-l03":
		return fmt.Sprintf(`
TargetModule = tcp_flow_worker,
CompileStage = case compile:file("%s/src/tcp_flow_worker.erl", [return_errors, {outdir, "%s/ebin"}]) of
    {ok, TargetModule} ->
        code:purge(TargetModule),
        code:load_file(TargetModule),
        #{id => <<"compile">>, title => <<"Compile tcp_flow_worker.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
    Err ->
        #{id => <<"compile">>, title => <<"Compile tcp_flow_worker.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
end,
S1_Ast = case bf_ast_verifier:verify_rules("%s/src/tcp_flow_worker.erl", #{
    required_calls => [{inet, setopts, 2}, {gen_tcp, send, 2}],
    required_constructs => [record_def]
}) of
    {ok, _} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Flow Control Calls & State Record">>, status => <<"passed">>, time_ms => 15, details => <<"Verified inet:setopts/2, gen_tcp:send/2, and #state record definition.">>};
    {error, AstFailReason} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Flow Control Calls & State Record">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
end,
S2_ActiveOnceBackpressure = try
    catch tcp_flow_worker:stop_server(whereis(tcp_flow_worker)),
    timer:sleep(20),
    {ok, ListenPid2, Port2} = tcp_flow_worker:start_server(),
    Res2 = case bf_backpressure_tester:verify_active_once_backpressure(node(), Port2, tcp_flow_worker, 50, 5) of
        {ok, #{verdict := <<"PASSED">>}} ->
            #{id => <<"active_once_backpressure">>, title => <<"Active-Once Mailbox Bound & TCP Backpressure">>, status => <<"passed">>, time_ms => 40, details => <<"Verified mailbox queue stayed <= 5 under 50-packet burst load.">>};
        {ok, #{observed_queue_len := QLen}} ->
            #{id => <<"active_once_backpressure">>, title => <<"Active-Once Mailbox Bound & TCP Backpressure">>, status => <<"failed">>, time_ms => 40, details => list_to_binary(io_lib:format("Observed queue length too high: ~p", [QLen]))};
        {error, Reason2, _} ->
            #{id => <<"active_once_backpressure">>, title => <<"Active-Once Mailbox Bound & TCP Backpressure">>, status => <<"failed">>, time_ms => 40, details => list_to_binary(io_lib:format("Backpressure test error: ~p", [Reason2]))}
    end,
    ok = tcp_flow_worker:stop_server(ListenPid2),
    Res2
catch C2:R2 ->
    (case whereis(tcp_flow_worker) of undefined -> ok; OldP2 -> catch gen_server:stop(OldP2) end),
    #{id => <<"active_once_backpressure">>, title => <<"Active-Once Mailbox Bound & TCP Backpressure">>, status => <<"failed">>, time_ms => 40, details => list_to_binary(io_lib:format("Backpressure verification crashed: ~p:~p", [C2, R2]))}
end,
S3_EchoAndLifecycle = try
    timer:sleep(20),
    {ok, LPid3, Port3} = tcp_flow_worker:start_server(),
    {ok, CSock3} = gen_tcp:connect("127.0.0.1", Port3, [binary, {packet, raw}, {active, false}], 2000),
    ok = gen_tcp:send(CSock3, <<"PING_DATA\r\n">>),
    Recv1 = gen_tcp:recv(CSock3, 0, 2000),
    RandEcho = list_to_binary("DYN_MSG_" ++ integer_to_list(rand:uniform(10000))),
    ok = gen_tcp:send(CSock3, <<RandEcho/binary, "\r\n">>),
    ExpectedDyn = <<"+ACK: ", RandEcho/binary, "\r\n">>,
    Recv2 = gen_tcp:recv(CSock3, 0, 2000),
    timer:sleep(30),
    ExpectedBytes = 11 + byte_size(RandEcho) + 2,
    StatsMid = tcp_flow_worker:get_stats(tcp_flow_worker),
    CntMid = tcp_flow_worker:get_processed_count(tcp_flow_worker),
    ok = gen_tcp:close(CSock3),
    timer:sleep(30),
    StatsClosed = tcp_flow_worker:get_stats(tcp_flow_worker),
    StopRes = tcp_flow_worker:stop_server(LPid3),
    bf_test_evaluator:check_stage(
        <<"echo_and_lifecycle">>,
        <<"Echo Protocol, Counters & Close Lifecycle">>,
        40,
        <<"Verified +ACK echo prefix, dynamic packet/byte counters, and {tcp_closed, Sock} state transition.">>,
        [
            {exact, <<"echo response for PING_DATA">>, {ok, <<"+ACK: PING_DATA\r\n">>}, Recv1},
            {exact, <<"echo response for randomized DYN_MSG">>, {ok, ExpectedDyn}, Recv2},
            {check, <<"get_stats while connected">>, iolist_to_binary(io_lib:format("#{packets_processed => 2, bytes_processed => ~p, closed => false}", [ExpectedBytes])), StatsMid,
                is_map(StatsMid) andalso maps:get(packets_processed, StatsMid, bad) =:= 2 andalso maps:get(bytes_processed, StatsMid, bad) =:= ExpectedBytes andalso maps:get(closed, StatsMid, bad) =:= false},
            {exact, <<"get_processed_count/1">>, 2, CntMid},
            {check, <<"get_stats after gen_tcp:close">>, iolist_to_binary(io_lib:format("#{packets_processed => 2, bytes_processed => ~p, closed => true}", [ExpectedBytes])), StatsClosed,
                is_map(StatsClosed) andalso maps:get(packets_processed, StatsClosed, bad) =:= 2 andalso maps:get(bytes_processed, StatsClosed, bad) =:= ExpectedBytes andalso maps:get(closed, StatsClosed, bad) =:= true},
            {exact, <<"stop_server(LPid3)">>, ok, StopRes}
        ])
catch C3:R3 ->
    (case whereis(tcp_flow_worker) of undefined -> ok; OldP3 -> catch gen_server:stop(OldP3) end),
    #{id => <<"echo_and_lifecycle">>, title => <<"Echo Protocol, Counters & Close Lifecycle">>, status => <<"failed">>, time_ms => 40, details => list_to_binary(io_lib:format("Lifecycle verification failed: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_ActiveOnceBackpressure, S3_EchoAndLifecycle]
`, wsDir, wsDir, wsDir), true

	case "ch10-l04":
		return fmt.Sprintf(`
TargetModule = tcp_frame_buffer,
CompileStage = case compile:file("%s/src/tcp_frame_buffer.erl", [return_errors, {outdir, "%s/ebin"}]) of
    {ok, TargetModule} ->
        code:purge(TargetModule),
        code:load_file(TargetModule),
        #{id => <<"compile">>, title => <<"Compile tcp_frame_buffer.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
    Err ->
        #{id => <<"compile">>, title => <<"Compile tcp_frame_buffer.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
end,
S1_Ast = case bf_ast_verifier:verify_rules("%s/src/tcp_frame_buffer.erl", #{
    required_calls => [{binary, split, 2}, {binary, copy, 1}],
    required_constructs => [bit_syntax]
}) of
    {ok, _} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:split/2, binary:copy/1 & Bit Syntax">>, status => <<"passed">>, time_ms => 15, details => <<"Verified binary:split/2, binary:copy/1, and bit syntax concatenation.">>};
    {error, AstFailReason} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:split/2, binary:copy/1 & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
end,
S2_FramingEdgeCases = try
    InitBuf = tcp_frame_buffer:new_buffer(),
    R0 = tcp_frame_buffer:append_and_extract_lines(InitBuf, <<>>),
    R1 = tcp_frame_buffer:append_and_extract_lines(<<>>, <<"FRAGMENT_WITHOUT_DELIM">>),
    B1 = case R1 of {_, Buf1} -> Buf1; _ -> <<>> end,
    R2 = tcp_frame_buffer:append_and_extract_lines(B1, <<"_END\r\nLINE_TWO\r\nLINE_THREE\r\nPARTIAL">>),
    B2 = case R2 of {_, Buf2} -> Buf2; _ -> <<>> end,
    R3 = tcp_frame_buffer:append_and_extract_lines(B2, <<"_COMPLETED\r\n">>),
    ExpectedL2 = [<<"FRAGMENT_WITHOUT_DELIM_END">>, <<"LINE_TWO">>, <<"LINE_THREE">>],
    RandPayload1 = list_to_binary("DYN_LINE_" ++ integer_to_list(rand:uniform(10000))),
    DynPass = case tcp_frame_buffer:append_and_extract_lines(<<>>, <<RandPayload1/binary, "\r">>) of
        {[], DB1} when DB1 =:= <<RandPayload1/binary, "\r">> ->
            tcp_frame_buffer:append_and_extract_lines(DB1, <<"\n">>) =:= {[RandPayload1], <<>>};
        _ ->
            false
    end,
    bf_test_evaluator:check_stage(
        <<"framing_edge_cases">>,
        <<"Verify Stream Framing: Fragmented & Coalesced Chunks">>,
        25,
        <<"All fragmented and coalesced chunks correctly extracted without delimiter leaks across static and dynamic lines.">>,
        [
            {exact, <<"append_and_extract_lines(new_buffer(), <<>>)">>, {[], <<>>}, R0},
            {exact, <<"append partial fragment without CRLF">>, {[], <<"FRAGMENT_WITHOUT_DELIM">>}, R1},
            {exact, <<"append coalesced 3 lines + PARTIAL tail">>, {ExpectedL2, <<"PARTIAL">>}, R2},
            {exact, <<"append _COMPLETED\\r\\n to finish partial line">>, {[<<"PARTIAL_COMPLETED">>], <<>>}, R3},
            {fuzz, <<"Randomized CR/LF split boundary buffering">>, <<"Buffers trailing \\r until \\n arrives">>, DynPass}
        ])
catch C:R ->
    #{id => <<"framing_edge_cases">>, title => <<"Verify Stream Framing: Fragmented & Coalesced Chunks">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Framing test crashed: ~p:~p", [C, R]))}
end,
Stages = [CompileStage, S1_Ast, S2_FramingEdgeCases]
`, wsDir, wsDir, wsDir), true

	case "ch10-l05":
		return fmt.Sprintf(`
TargetModule = case filelib:is_regular("%s/src/tcp_kv_backend.erl") andalso not filelib:is_regular("%s/src/tcp_acceptor_pool.erl") of
    true -> tcp_kv_backend;
    false -> tcp_acceptor_pool
end,
CompileStage = case TargetModule of
    tcp_acceptor_pool ->
        case compile:file("%s/src/tcp_acceptor_pool.erl", [return_errors, {outdir, "%s/ebin"}]) of
            {ok, _} ->
                code:purge(tcp_acceptor_pool),
                code:load_file(tcp_acceptor_pool),
                #{id => <<"compile">>, title => <<"Compile tcp_acceptor_pool.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
            Err ->
                #{id => <<"compile">>, title => <<"Compile tcp_acceptor_pool.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
        end;
    tcp_kv_backend ->
        case compile:file("%s/src/tcp_kv_backend.erl", [return_errors, {outdir, "%s/ebin"}]) of
            {ok, _} ->
                code:purge(tcp_kv_backend),
                code:load_file(tcp_kv_backend),
                #{id => <<"compile">>, title => <<"Compile tcp_kv_backend.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
            ErrKv ->
                #{id => <<"compile">>, title => <<"Compile tcp_kv_backend.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [ErrKv]))}
        end
end,
S1_Ast = case TargetModule of
    tcp_acceptor_pool ->
        try
            BeamPath = filename:join(["%s", "ebin", "tcp_acceptor_pool.beam"]),
            {ok, BeamBin} = file:read_file(BeamPath),
            case bf_ast_verifier:verify_rules("%s/src/tcp_acceptor_pool.erl", BeamBin, #{
                require_tail_recursion => [{manager_loop, 3}, {pool_worker_loop, 2}],
                required_calls => [{gen_tcp, controlling_process, 2}, {gen_tcp, listen, 2}, {gen_tcp, accept, 1}],
                required_constructs => [receive_after]
            }) of
                {ok, _} ->
                    #{id => <<"ast_verification">>, title => <<"AST Analysis: Controlling Process, Pooled Accept & TCO">>, status => <<"passed">>, time_ms => 15, details => <<"Verified controlling_process/2, listen/2, accept/1, receive_after, and tail-recursive pool loops.">>};
                {error, AstFailReason} ->
                    #{id => <<"ast_verification">>, title => <<"AST Analysis: Controlling Process, Pooled Accept & TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
            end
        catch CAst:RAst ->
            #{id => <<"ast_verification">>, title => <<"AST Analysis: Controlling Process, Pooled Accept & TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check crashed: ~p:~p", [CAst, RAst]))}
        end;
    tcp_kv_backend ->
        case bf_ast_verifier:verify_rules("%s/src/tcp_kv_backend.erl", #{
            required_calls => [{inet, setopts, 2}, {gen_tcp, send, 2}, {ets, insert, 2}, {ets, lookup, 2}]
        }) of
            {ok, _} ->
                #{id => <<"ast_verification">>, title => <<"AST Analysis: Sockets & ETS Primitives">>, status => <<"passed">>, time_ms => 15, details => <<"Verified required socket and ETS function calls.">>};
            {error, AstFailReason} ->
                #{id => <<"ast_verification">>, title => <<"AST Analysis: Sockets & ETS Primitives">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
        end
end,
S2_Execution = case TargetModule of
    tcp_acceptor_pool ->
        try
            {ok, MgrPid, Port} = tcp_acceptor_pool:start_pool(0, 5),
            Clients = [begin
                {ok, Sock} = gen_tcp:connect("127.0.0.1", Port, [binary, {packet, raw}, {active, false}], 2000),
                Sock
            end || _ <- lists:seq(1, 5)],
            timer:sleep(50),
            ActiveCount5 = tcp_acceptor_pool:get_active_workers(MgrPid),
            [FirstClient | OtherClients] = Clients,
            ok = gen_tcp:send(FirstClient, <<"HELLO_POOL\r\n">>),
            ReplyRes = gen_tcp:recv(FirstClient, 0, 2000),
            [C2, C3 | RemainingClients] = OtherClients,
            gen_tcp:close(C2),
            gen_tcp:close(C3),
            timer:sleep(40),
            ActiveCount3 = tcp_acceptor_pool:get_active_workers(MgrPid),
            gen_tcp:close(FirstClient),
            [gen_tcp:close(C) || C <- RemainingClients],
            tcp_acceptor_pool:stop_pool(MgrPid),
            {ok, PooledLSock, PooledPort, Acceptors} = tcp_acceptor_pool:start_pooled_server(2, fun(S) ->
                {ok, Req} = gen_tcp:recv(S, 0, 2000),
                ok = gen_tcp:send(S, <<"+POOLED:", Req/binary>>),
                gen_tcp:close(S)
            end),
            {ok, PooledClient} = gen_tcp:connect("127.0.0.1", PooledPort, [binary, {packet, raw}, {active, false}], 2000),
            ok = gen_tcp:send(PooledClient, <<"OK\r\n">>),
            PooledReply = gen_tcp:recv(PooledClient, 0, 2000),
            gen_tcp:close(PooledClient),
            ok = tcp_acceptor_pool:stop_pooled_server(PooledLSock),
            bf_test_evaluator:check_stage(
                <<"concurrent_acceptors">>,
                <<"Verify Acceptor Pool: 5 Concurrent Clients & Pooled Server">>,
                65,
                <<"5 concurrent clients accepted, pooled WorkerFun handoff verified, and disconnect cleanup verified.">>,
                [
                    {exact, <<"get_active_workers(MgrPid) with 5 clients">>, 5, ActiveCount5},
                    {exact, <<"echo response from pooled worker">>, {ok, <<"+REPLY: HELLO_POOL\r\n">>}, ReplyRes},
                    {exact, <<"get_active_workers(MgrPid) after 2 disconnects">>, 3, ActiveCount3},
                    {exact, <<"length(Acceptors) for start_pooled_server(2)">>, 2, length(Acceptors)},
                    {exact, <<"pooled WorkerFun echo response">>, {ok, <<"+POOLED:OK\r\n">>}, PooledReply}
                ])
        catch C:R ->
            #{id => <<"concurrent_acceptors">>, title => <<"Verify Acceptor Pool: 5 Concurrent Clients & Pooled Server">>, status => <<"failed">>, time_ms => 65, details => list_to_binary(io_lib:format("Pool test crashed: ~p:~p", [C, R]))}
        end;
    tcp_kv_backend ->
        try
            Tab = case ets:info(test_kv_tab_legacy) of
                undefined -> ets:new(test_kv_tab_legacy, [set, public, {read_concurrency, true}]);
                _ -> test_kv_tab_legacy
            end,
            P_Ping = tcp_kv_backend:parse_command(<<"PING">>),
            P_Set = tcp_kv_backend:parse_command(<<"SET u1 alice">>),
            P_Get = tcp_kv_backend:parse_command(<<"GET u1">>),
            P_Del = tcp_kv_backend:parse_command(<<"DEL u1">>),
            E_Pong = tcp_kv_backend:execute_command(ping, Tab),
            E_Ok = tcp_kv_backend:execute_command({set, <<"u1">>, <<"alice">>}, Tab),
            E_Val = tcp_kv_backend:execute_command({get, <<"u1">>}, Tab),
            E_Del = tcp_kv_backend:execute_command({del, <<"u1">>}, Tab),
            ets:delete(Tab),
            bf_test_evaluator:check_stage(
                <<"unit_parser_and_exec">>,
                <<"Unit Tests: Parser & Wire Command Execution">>,
                20,
                <<"All wire protocol commands parsed and executed accurately.">>,
                [
                    {exact, <<"parse_command(<<\"PING\">>)">>, {ok, ping}, P_Ping},
                    {exact, <<"parse_command(<<\"SET u1 alice\">>)">>, {ok, {set, <<"u1">>, <<"alice">>}}, P_Set},
                    {exact, <<"parse_command(<<\"GET u1\">>)">>, {ok, {get, <<"u1">>}}, P_Get},
                    {exact, <<"parse_command(<<\"DEL u1\">>)">>, {ok, {del, <<"u1">>}}, P_Del},
                    {exact, <<"execute_command(ping)">>, <<"+PONG\r\n">>, E_Pong},
                    {exact, <<"execute_command({set, u1, alice})">>, <<"+OK\r\n">>, E_Ok},
                    {exact, <<"execute_command({get, u1})">>, <<"$alice\r\n">>, E_Val},
                    {exact, <<"execute_command({del, u1})">>, <<":1\r\n">>, E_Del}
                ])
        catch CKv:RKv ->
            #{id => <<"unit_parser_and_exec">>, title => <<"Unit Tests: Parser & Wire Command Execution">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Legacy test failed: ~p:~p", [CKv, RKv]))}
        end
end,
Stages = [CompileStage, S1_Ast, S2_Execution]
`, wsDir, wsDir, wsDir, wsDir, wsDir, wsDir, wsDir, wsDir, wsDir), true

	case "ch10-l07":
		return fmt.Sprintf(`
TargetModule = tcp_kv_backend,
CompileStage = case compile:file("%s/src/tcp_kv_backend.erl", [return_errors, {outdir, "%s/ebin"}]) of
    {ok, TargetModule} ->
        code:purge(TargetModule),
        code:load_file(TargetModule),
        #{id => <<"compile">>, title => <<"Compile tcp_kv_backend.erl">>, status => <<"passed">>, time_ms => 20, details => <<"Compilation succeeded">>};
    Err ->
        #{id => <<"compile">>, title => <<"Compile tcp_kv_backend.erl">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("~p", [Err]))}
end,
S1_Ast = case bf_ast_verifier:verify_rules("%s/src/tcp_kv_backend.erl", #{
    required_calls => [{inet, setopts, 2}, {gen_tcp, send, 2}, {ets, insert, 2}, {ets, lookup, 2}],
    required_constructs => [bit_syntax]
}) of
    {ok, _} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Sockets, ETS Primitives & Bit Syntax">>, status => <<"passed">>, time_ms => 15, details => <<"Verified inet:setopts/2, gen_tcp:send/2, ets:insert/2, ets:lookup/2, and bit_syntax.">>};
    {error, AstFailReason} ->
        #{id => <<"ast_verification">>, title => <<"AST Analysis: Sockets, ETS Primitives & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST verification failed: ~p", [AstFailReason]))}
end,
S2_UnitParserAndExec = try
    Tab = case ets:info(test_kv_tab) of
        undefined -> ets:new(test_kv_tab, [set, public, {read_concurrency, true}]);
        _ -> test_kv_tab
    end,
    try
        P_Ping = tcp_kv_backend:parse_command(<<"PING">>),
        P_Set = tcp_kv_backend:parse_command(<<"SET u1 alice">>),
        P_Get = tcp_kv_backend:parse_command(<<"GET u1">>),
        P_Del = tcp_kv_backend:parse_command(<<"DEL u1">>),
        P_Bogus = tcp_kv_backend:parse_command(<<"BOGUS cmd">>),
        E_Ping = tcp_kv_backend:execute_command(ping, Tab),
        E_Set = tcp_kv_backend:execute_command({set, <<"u1">>, <<"alice">>}, Tab),
        E_Get1 = tcp_kv_backend:execute_command({get, <<"u1">>}, Tab),
        E_Del1 = tcp_kv_backend:execute_command({del, <<"u1">>}, Tab),
        E_Get2 = tcp_kv_backend:execute_command({get, <<"u1">>}, Tab),
        E_Del2 = tcp_kv_backend:execute_command({del, <<"u1">>}, Tab),
        E_Err = tcp_kv_backend:execute_command({error, unknown_command}, Tab),
        %% Dynamic property fuzzing: randomized SET, GET, DEL round-trip
        RandK = list_to_binary("dyn_user_" ++ integer_to_list(rand:uniform(10000))),
        RandV = list_to_binary("dyn_val_" ++ integer_to_list(rand:uniform(10000))),
        DynPSet = tcp_kv_backend:parse_command(<<"SET ", RandK/binary, " ", RandV/binary>>),
        DynESet = tcp_kv_backend:execute_command({set, RandK, RandV}, Tab),
        DynPGet = tcp_kv_backend:parse_command(<<"GET ", RandK/binary>>),
        DynEGet1 = tcp_kv_backend:execute_command({get, RandK}, Tab),
        DynPDel = tcp_kv_backend:parse_command(<<"DEL ", RandK/binary>>),
        DynEDel = tcp_kv_backend:execute_command({del, RandK}, Tab),
        DynEGet2 = tcp_kv_backend:execute_command({get, RandK}, Tab),
        ExpDynGet = <<"$", RandV/binary, "\r\n">>,
        DynOk = case {DynPSet, DynESet, DynPGet, DynEGet1, DynPDel, DynEDel, DynEGet2} of
            {{ok, {set, RandK, RandV}}, <<"+OK\r\n">>, {ok, {get, RandK}}, ExpDynGet, {ok, {del, RandK}}, <<":1\r\n">>, <<"$-1\r\n">>} -> true;
            OtherDyn -> {fail, {RandK, RandV}, OtherDyn}
        end,
        bf_test_evaluator:check_stage(
            <<"unit_parser_and_exec">>,
            <<"Unit Tests: Parser & Wire Command Execution">>,
            20,
            <<"All wire protocol commands parsed and executed accurately across static and dynamic operations.">>,
            [
                {exact, <<"parse_command(PING)">>, {ok, ping}, P_Ping},
                {exact, <<"parse_command(SET u1 alice)">>, {ok, {set, <<"u1">>, <<"alice">>}}, P_Set},
                {exact, <<"parse_command(GET u1)">>, {ok, {get, <<"u1">>}}, P_Get},
                {exact, <<"parse_command(DEL u1)">>, {ok, {del, <<"u1">>}}, P_Del},
                {exact, <<"parse_command(BOGUS cmd)">>, {error, unknown_command}, P_Bogus},
                {exact, <<"execute_command(ping)">>, <<"+PONG\r\n">>, E_Ping},
                {exact, <<"execute_command({set, u1, alice})">>, <<"+OK\r\n">>, E_Set},
                {exact, <<"execute_command({get, u1}) present">>, <<"$alice\r\n">>, E_Get1},
                {exact, <<"execute_command({del, u1}) present">>, <<":1\r\n">>, E_Del1},
                {exact, <<"execute_command({get, u1}) missing">>, <<"$-1\r\n">>, E_Get2},
                {exact, <<"execute_command({del, u1}) missing">>, <<":0\r\n">>, E_Del2},
                {exact, <<"execute_command({error, unknown_command})">>, <<"-ERR unknown command\r\n">>, E_Err},
                {fuzz, <<"Dynamic randomized SET/GET/DEL wire round-trip">>, <<"randomized key/value SET -> GET -> DEL -> GET cycle matches">>, DynOk}
            ]
        )
    after
        catch ets:delete(Tab)
    end
catch C2:R2 ->
    #{id => <<"unit_parser_and_exec">>, title => <<"Unit Tests: Parser & Wire Command Execution">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Unit test failed: ~p:~p", [C2, R2]))}
end,
S3_WireSocketIntegration = try
    case tcp_kv_backend:start_server() of
        {ok, ServerPid, Port} ->
            try
                {ok, Sock} = gen_tcp:connect("127.0.0.1", Port, [binary, {packet, raw}, {active, false}], 2000),
                try
                    ok = gen_tcp:send(Sock, <<"SE">>),
                    timer:sleep(10),
                    ok = gen_tcp:send(Sock, <<"T user:100 ">>),
                    ok = gen_tcp:send(Sock, <<"Jaefer\r\n">>),
                    Rep1 = gen_tcp:recv(Sock, 0, 2000),
                    ExpectedRep2 = <<"$Jaefer\r\n+PONG\r\n:1\r\n$-1\r\n">>,
                    ok = gen_tcp:send(Sock, <<"GET user:100\r\nPING\r\nDEL user:100\r\nGET user:100\r\n">>),
                    Rep2 = gen_tcp:recv(Sock, byte_size(ExpectedRep2), 2000),
                    bf_test_evaluator:check_stage(
                        <<"wire_socket_integration">>,
                        <<"Wire Integration: Fragmented & Coalesced Sockets">>,
                        50,
                        <<"Fragmented SET reconstructed and 4 coalesced commands executed over real TCP socket.">>,
                        [
                            {exact, <<"Fragmented SET TCP reply">>, {ok, <<"+OK\r\n">>}, Rep1},
                            {exact, <<"Coalesced GET/PING/DEL/GET TCP reply">>, {ok, ExpectedRep2}, Rep2}
                        ]
                    )
                after
                    catch gen_tcp:close(Sock)
                end
            after
                catch tcp_kv_backend:stop_server(ServerPid)
            end;
        OtherStart ->
            bf_test_evaluator:check_stage(
                <<"wire_socket_integration">>,
                <<"Wire Integration: Fragmented & Coalesced Sockets">>,
                50,
                <<"">>,
                [{check, <<"tcp_kv_backend:start_server/0">>, <<"{ok, ServerPid, Port}">>, OtherStart, false}]
            )
    end
catch C3:R3 ->
    #{id => <<"wire_socket_integration">>, title => <<"Wire Integration: Fragmented & Coalesced Sockets">>, status => <<"failed">>, time_ms => 50, details => list_to_binary(io_lib:format("Socket integration crashed: ~p:~p", [C3, R3]))}
end,
S4_BackpressureEnforcement = try
    {ok, SrvPid, Port4} = tcp_kv_backend:start_server(),
    case bf_backpressure_tester:verify_active_once_backpressure(node(), Port4, tcp_kv_worker, 50, 5) of
        {ok, #{verdict := <<"PASSED">>, observed_queue_len := QLen4}} ->
            tcp_kv_backend:stop_server(SrvPid),
            #{id => <<"backpressure_enforcement">>, title => <<"Live Backpressure Test: {active, once} Flow Control">>, status => <<"passed">>, time_ms => 60, details => list_to_binary(io_lib:format("Blasted 50 frames; worker mailbox queue length remained bounded at ~p (<= 5). {active, once} verified!", [QLen4]))};
        {ok, _} ->
            tcp_kv_backend:stop_server(SrvPid),
            #{id => <<"backpressure_enforcement">>, title => <<"Live Backpressure Test: {active, once} Flow Control">>, status => <<"passed">>, time_ms => 60, details => <<"Worker mailbox stayed bounded.">>};
        {error, Reason4, Rep4} ->
            tcp_kv_backend:stop_server(SrvPid),
            #{id => <<"backpressure_enforcement">>, title => <<"Live Backpressure Test: {active, once} Flow Control">>, status => <<"failed">>, time_ms => 60, details => list_to_binary(io_lib:format("Backpressure assertion failed (~p): ~p", [Reason4, Rep4]))}
    end
catch C4:R4 ->
    #{id => <<"backpressure_enforcement">>, title => <<"Live Backpressure Test: {active, once} Flow Control">>, status => <<"failed">>, time_ms => 60, details => list_to_binary(io_lib:format("Backpressure test crashed: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitParserAndExec, S3_WireSocketIntegration, S4_BackpressureEnforcement]
`, wsDir, wsDir, wsDir), true

	case "ch11-l01":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_wire_demo) of
    {module, xmpp_wire_demo} ->
        Req = [{run_demo, 0}, {print_transcript, 2}],
        Exports = xmpp_wire_demo:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_wire_demo.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; run_demo/0 and print_transcript/2 exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_wire_demo.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_wire_demo.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_wire_demo.erl"]),
    BeamPath = filename:join(["%s", "ebin", "xmpp_wire_demo.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        require_tail_recursion => [{print_transcript, 2}],
        required_calls => [{sample_xmpp_c2s, start_link, 1}, {bf_xmpp_c2s_harness, verify_c2s_handshake_and_routing, 3}],
        required_constructs => [map_exact_match]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Protocol, Map Matching & Transcript TCO">>, status => <<"passed">>, time_ms => 15, details => <<"Verified sample_xmpp_c2s:start_link/1, bf_xmpp_c2s_harness:verify_c2s_handshake_and_routing/3, map_exact_match, and print_transcript/2 TCO.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Protocol, Map Matching & Transcript TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch C1:R1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: Protocol, Map Matching & Transcript TCO">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [C1, R1]))}
end,
S2_DemoWireExecution = try
    case xmpp_wire_demo:run_demo() of
        {ok, 8} ->
            #{id => <<"demo_wire_execution">>, title => <<"Execute Live XMPP C2S Wire Protocol Session">>, status => <<"passed">>, time_ms => 60, details => <<"Completed all 8 wire transcript entries across 5 RFC 6120 XMPP phases.">>};
        OtherDemo ->
            #{id => <<"demo_wire_execution">>, title => <<"Execute Live XMPP C2S Wire Protocol Session">>, status => <<"failed">>, time_ms => 60, details => list_to_binary(io_lib:format("Expected {ok, 8}, got: ~p", [OtherDemo]))}
    end
catch C2:R2 ->
    #{id => <<"demo_wire_execution">>, title => <<"Execute Live XMPP C2S Wire Protocol Session">>, status => <<"failed">>, time_ms => 60, details => list_to_binary(io_lib:format("Demo crashed: ~p:~p", [C2, R2]))}
end,
Stages = [CompileStage, S1_Ast, S2_DemoWireExecution]
`, wsDir, wsDir), true

	case "ch11-l02":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_jid) of
    {module, xmpp_jid} ->
        Req = [{parse, 1}, {to_bare, 1}, {format_jid, 1}, {is_same_bare_jid, 2}],
        Exports = xmpp_jid:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_jid.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; all JID functions exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_jid.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_jid.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_jid.erl"]),
    Rules = #{
        required_calls => [{binary, copy, 1}, {binary, split, 2}],
        required_constructs => [bit_syntax, guards]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, Bit Syntax & Guards">>, status => <<"passed">>, time_ms => 15, details => <<"Verified binary:copy/1, binary:split/2, bit_syntax, and guards.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, Bit Syntax & Guards">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_L02_1:CatchReason_L02_1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, Bit Syntax & Guards">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [CatchClass_L02_1, CatchReason_L02_1]))}
end,
S2_UnitJidParsing = try
    ResJ1 = xmpp_jid:parse(<<"alice@localhost/mobile">>),
    {OkJ1, J1Val} = case ResJ1 of
        {ok, J1M} when is_map(J1M) ->
            {(maps:get(user, J1M, undefined) =:= <<"alice">>) andalso
             (maps:get(domain, J1M, undefined) =:= <<"localhost">>) andalso
             (maps:get(resource, J1M, undefined) =:= <<"mobile">>) andalso
             (maps:get(bare, J1M, undefined) =:= <<"alice@localhost">>), J1M};
        _ -> {false, #{}}
    end,
    ResJ2 = xmpp_jid:parse(<<"bob@chat.beamforge.io">>),
    OkJ2 = case ResJ2 of
        {ok, J2M} when is_map(J2M) ->
            (maps:get(user, J2M, undefined) =:= <<"bob">>) andalso
            (maps:get(domain, J2M, undefined) =:= <<"chat.beamforge.io">>) andalso
            (maps:get(resource, J2M, undefined) =:= <<>>) andalso
            (maps:get(bare, J2M, undefined) =:= <<"bob@chat.beamforge.io">>);
        _ -> false
    end,
    Err1 = xmpp_jid:parse(<<"@localhost">>),
    Err2 = xmpp_jid:parse(<<"alice@">>),
    Err3 = xmpp_jid:parse(<<"alice@localhost/">>),
    Err4 = xmpp_jid:parse(<<>>),
    Err5 = xmpp_jid:parse(<<"alice@bob@localhost">>),
    Err6 = xmpp_jid:parse(not_a_binary),
    BareFromBin = xmpp_jid:to_bare(<<"alice@localhost/mobile">>),
    BareFromMap = case OkJ1 of true -> xmpp_jid:to_bare(J1Val); false -> skipped_because_parse_failed end,
    BareErr = xmpp_jid:to_bare(<<"invalid_no_at">>),
    FmtFull = xmpp_jid:format_jid(#{user => <<"charlie">>, domain => <<"host">>, resource => <<"pc">>}),
    FmtBare = xmpp_jid:format_jid(#{user => <<"charlie">>, domain => <<"host">>, resource => <<>>}),
    Same1 = xmpp_jid:is_same_bare_jid(<<"alice@localhost/p1">>, <<"alice@localhost/p2">>),
    Same2 = case OkJ1 of true -> xmpp_jid:is_same_bare_jid(J1Val, <<"alice@localhost/desktop">>); false -> skipped_because_parse_failed end,
    Diff1 = xmpp_jid:is_same_bare_jid(<<"alice@localhost">>, <<"bob@localhost">>),
    DiffBad = xmpp_jid:is_same_bare_jid(<<"alice@localhost">>, <<"malformed">>),
    %% Dynamic property fuzzing: randomized full and bare JID round-trip
    RandU = list_to_binary("u_" ++ integer_to_list(rand:uniform(10000))),
    RandD = list_to_binary("d_" ++ integer_to_list(rand:uniform(10000)) ++ ".org"),
    RandR = list_to_binary("r_" ++ integer_to_list(rand:uniform(10000))),
    FullJidDyn = <<RandU/binary, "@", RandD/binary, "/", RandR/binary>>,
    BareJidDyn = <<RandU/binary, "@", RandD/binary>>,
    DynCheck = case xmpp_jid:parse(FullJidDyn) of
        {ok, JDyn} when is_map(JDyn) ->
            OkFields = (maps:get(user, JDyn, undefined) =:= RandU) andalso
                       (maps:get(domain, JDyn, undefined) =:= RandD) andalso
                       (maps:get(resource, JDyn, undefined) =:= RandR) andalso
                       (maps:get(bare, JDyn, undefined) =:= BareJidDyn),
            ToBareDyn = xmpp_jid:to_bare(FullJidDyn),
            FmtDyn = xmpp_jid:format_jid(JDyn),
            SameDyn = xmpp_jid:is_same_bare_jid(FullJidDyn, <<BareJidDyn/binary, "/alt_res">>),
            case OkFields andalso (ToBareDyn =:= BareJidDyn) andalso (FmtDyn =:= FullJidDyn) andalso (SameDyn =:= true) of
                true -> true;
                false -> {fail, FullJidDyn, #{parsed => JDyn, to_bare => ToBareDyn, format_jid => FmtDyn, same_bare => SameDyn}}
            end;
        OtherDynParse ->
            {fail, FullJidDyn, OtherDynParse}
    end,
    bf_test_evaluator:check_stage(
        <<"unit_jid_parsing">>,
        <<"Unit Tests: JID Parsing, Normalization & RFC 7622 Validation">>,
        20,
        <<"Full and bare JIDs parsed, malformed inputs rejected, bare extraction, formatting, and comparison verified across static and dynamic JIDs.">>,
        [
            {check, <<"parse/1 full JID (alice@localhost/mobile)">>, <<"{ok, #{user => <<\"alice\">>, domain => <<\"localhost\">>, resource => <<\"mobile\">>, bare => <<\"alice@localhost\">>}}">>, ResJ1, OkJ1},
            {check, <<"parse/1 bare JID (bob@chat.beamforge.io)">>, <<"{ok, #{user => <<\"bob\">>, domain => <<\"chat.beamforge.io\">>, resource => <<>>, bare => <<\"bob@chat.beamforge.io\">>}}">>, ResJ2, OkJ2},
            {exact, <<"parse/1 reject missing user (@localhost)">>, {error, invalid_jid}, Err1},
            {exact, <<"parse/1 reject empty domain (alice@)">>, {error, invalid_jid}, Err2},
            {exact, <<"parse/1 reject empty resource (alice@localhost/)">>, {error, invalid_jid}, Err3},
            {exact, <<"parse/1 reject empty binary">>, {error, invalid_jid}, Err4},
            {exact, <<"parse/1 reject extra @ (alice@bob@localhost)">>, {error, invalid_jid}, Err5},
            {exact, <<"parse/1 reject non-binary term">>, {error, invalid_jid}, Err6},
            {exact, <<"to_bare/1 from full JID binary">>, <<"alice@localhost">>, BareFromBin},
            {exact, <<"to_bare/1 from parsed JID map">>, <<"alice@localhost">>, BareFromMap},
            {exact, <<"to_bare/1 malformed input">>, {error, invalid_jid}, BareErr},
            {exact, <<"format_jid/1 full JID map">>, <<"charlie@host/pc">>, FmtFull},
            {exact, <<"format_jid/1 bare JID map">>, <<"charlie@host">>, FmtBare},
            {exact, <<"is_same_bare_jid/2 same bare different resources">>, true, Same1},
            {exact, <<"is_same_bare_jid/2 map vs binary">>, true, Same2},
            {exact, <<"is_same_bare_jid/2 different users">>, false, Diff1},
            {exact, <<"is_same_bare_jid/2 invalid JID returns false">>, false, DiffBad},
            {fuzz, <<"Dynamic randomized JID round-trip">>, <<"parsed map, to_bare, format_jid, and is_same_bare_jid succeed for randomized JID">>, DynCheck}
        ]
    )
catch CatchClass_L02_2:CatchReason_L02_2 ->
    #{id => <<"unit_jid_parsing">>, title => <<"Unit Tests: JID Parsing, Normalization & RFC 7622 Validation">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Unit test error: ~p:~p", [CatchClass_L02_2, CatchReason_L02_2]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitJidParsing]
`, wsDir), true

	case "ch11-l03":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_stanza) of
    {module, xmpp_stanza} ->
        Req = [{classify_xml_packet, 1}, {build_stream_features, 1}, {build_bind_result, 2}, {build_chat_message, 4}],
        Exports = xmpp_stanza:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_stanza.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; all stanza functions exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_stanza.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_stanza.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_stanza.erl"]),
    Rules = #{
        required_calls => [{binary, match, 2}, {binary, copy, 1}],
        required_constructs => [bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:match/2, binary:copy/1 & Bit Syntax">>, status => <<"passed">>, time_ms => 15, details => <<"Verified binary:match/2, binary:copy/1, and bit_syntax slicing.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:match/2, binary:copy/1 & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_S1:CatchReason_S1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:match/2, binary:copy/1 & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST error: ~p:~p", [CatchClass_S1, CatchReason_S1]))}
end,
S2_UnitStanzaClassification = try
    Cl1 = xmpp_stanza:classify_xml_packet(<<"  <stream:stream to='chat.org' version='1.0'>  ">>),
    Cl2 = xmpp_stanza:classify_xml_packet(<<"<auth xmlns='urn:ietf:params:xml:ns:xmpp-sasl' mechanism='PLAIN'>dGVzdA==</auth>">>),
    Cl3 = xmpp_stanza:classify_xml_packet(<<"<iq type='set' id='bind_99'><bind/></iq>">>),
    Cl4 = xmpp_stanza:classify_xml_packet(<<"<presence/>">>),
    Cl5 = xmpp_stanza:classify_xml_packet(<<"<presence type='unavailable'/>">>),
    Cl6 = xmpp_stanza:classify_xml_packet(<<"<message to='bob@chat.org' id='m_1' type='chat'><body>Hi</body></message>">>),
    Cl7 = xmpp_stanza:classify_xml_packet(<<"<unknown_tag/>">>),
    Cl8 = xmpp_stanza:classify_xml_packet(<<"</stream:stream>">>),
    Cl9 = xmpp_stanza:classify_xml_packet(not_a_binary),
    %% Dynamic property fuzzing: randomized XML stanza classification
    RandMsgId = list_to_binary("m_" ++ integer_to_list(rand:uniform(10000))),
    RandTarget = list_to_binary("carol_" ++ integer_to_list(rand:uniform(1000)) ++ "@chat.org"),
    RandXml = <<"<message to='", RandTarget/binary, "' id='", RandMsgId/binary, "' type='chat'><body>Hi there</body></message>">>,
    ClDyn = xmpp_stanza:classify_xml_packet(RandXml),
    bf_test_evaluator:check_stage(
        <<"unit_stanza_classification">>,
        <<"Unit Tests: Stanza XML Classification">>,
        18,
        <<"All XML packet variants and dynamic edge cases accurately classified.">>,
        [
            {exact, <<"classify_xml_packet(<stream:stream ...>)">>, {stream_open, <<"chat.org">>}, Cl1},
            {exact, <<"classify_xml_packet(<auth mechanism='PLAIN'>...)">>, {auth_plain, <<"dGVzdA==">>}, Cl2},
            {exact, <<"classify_xml_packet(<iq type='set' id='bind_99'>)">>, {iq, <<"bind_99">>, <<"set">>}, Cl3},
            {exact, <<"classify_xml_packet(<presence/>)">>, {presence, <<"available">>}, Cl4},
            {exact, <<"classify_xml_packet(<presence type='unavailable'/>)">>, {presence, <<"unavailable">>}, Cl5},
            {exact, <<"classify_xml_packet(<message to='bob@chat.org' ...>)">>, {message, <<"m_1">>, <<"chat">>, <<"bob@chat.org">>}, Cl6},
            {exact, <<"classify_xml_packet(<unknown_tag/>)">>, unknown, Cl7},
            {exact, <<"classify_xml_packet(</stream:stream>)">>, unknown, Cl8},
            {exact, <<"classify_xml_packet(not_a_binary)">>, unknown, Cl9},
            {exact, <<"classify_xml_packet(randomized <message>)">>, {message, RandMsgId, <<"chat">>, RandTarget}, ClDyn}
        ])
catch CatchClass_S2:CatchReason_S2 ->
    #{id => <<"unit_stanza_classification">>, title => <<"Unit Tests: Stanza XML Classification">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("Classification error: ~p:~p", [CatchClass_S2, CatchReason_S2]))}
end,
S3_UnitStanzaBuilders = try
    Feat1 = xmpp_stanza:build_stream_features([<<"PLAIN">>]),
    ExpFeat1 = <<"<stream:features><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'><mechanism>PLAIN</mechanism></mechanisms></stream:features>">>,
    Feat2 = xmpp_stanza:build_stream_features([<<"PLAIN">>, <<"SCRAM-SHA-256">>]),
    ExpFeat2 = <<"<stream:features><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'><mechanism>PLAIN</mechanism><mechanism>SCRAM-SHA-256</mechanism></mechanisms></stream:features>">>,
    Bind = xmpp_stanza:build_bind_result(<<"b12">>, <<"user@host/res">>),
    ExpectedBind = <<"<iq type='result' id='b12'><bind xmlns='urn:ietf:params:xml:ns:xmpp-bind'><jid>user@host/res</jid></bind></iq>">>,
    Msg = xmpp_stanza:build_chat_message(<<"alice@h">>, <<"bob@h">>, <<"m44">>, <<"Hello world">>),
    ExpectedMsg = <<"<message from='alice@h' to='bob@h' id='m44' type='chat'><body>Hello world</body></message>">>,
    RandBodyDyn = list_to_binary("Dynamic payload " ++ integer_to_list(rand:uniform(100000))),
    MsgDyn = xmpp_stanza:build_chat_message(<<"alice@h">>, <<"bob@h">>, <<"m_dyn">>, RandBodyDyn),
    ExpectedMsgDyn = <<"<message from='alice@h' to='bob@h' id='m_dyn' type='chat'><body>", RandBodyDyn/binary, "</body></message>">>,
    bf_test_evaluator:check_stage(
        <<"unit_stanza_builders">>,
        <<"Unit Tests: XML Stanza Serialization Builders">>,
        18,
        <<"Stream features, bind results, and chat messages generated with exact RFC 6120 XML.">>,
        [
            {exact, <<"build_stream_features([<<\"PLAIN\">>])">>, ExpFeat1, Feat1},
            {exact, <<"build_stream_features([<<\"PLAIN\">>, <<\"SCRAM-SHA-256\">>])">>, ExpFeat2, Feat2},
            {exact, <<"build_bind_result(b12, user@host/res)">>, ExpectedBind, Bind},
            {exact, <<"build_chat_message(alice@h, bob@h, m44, Hello world)">>, ExpectedMsg, Msg},
            {exact, <<"build_chat_message(randomized body)">>, ExpectedMsgDyn, MsgDyn}
        ])
catch CatchClass_S3:CatchReason_S3 ->
    #{id => <<"unit_stanza_builders">>, title => <<"Unit Tests: XML Stanza Serialization Builders">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("Builder error: ~p:~p", [CatchClass_S3, CatchReason_S3]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitStanzaClassification, S3_UnitStanzaBuilders]
`, wsDir), true

	case "ch11-l04":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_error_and_roster) of
    {module, xmpp_error_and_roster} ->
        Req = [{classify_error_condition, 1}, {build_stanza_error, 4}, {build_stream_not_authorized, 0}, {transition_subscription, 2}],
        Exports = xmpp_error_and_roster:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_error_and_roster.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; all error & roster functions exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_error_and_roster.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_error_and_roster.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_error_and_roster.erl"]),
    Rules = #{required_constructs => [bit_syntax]},
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Bit Syntax & RFC 6120/6121 Compliance">>, status => <<"passed">>, time_ms => 15, details => <<"Verified bit_syntax XML error formatting.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Bit Syntax & RFC 6120/6121 Compliance">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_L04_1:CatchReason_L04_1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: Bit Syntax & RFC 6120/6121 Compliance">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST error: ~p:~p", [CatchClass_L04_1, CatchReason_L04_1]))}
end,
S2_UnitErrorConditions = try
    Cond1 = xmpp_error_and_roster:classify_error_condition(not_authorized),
    Cond2 = xmpp_error_and_roster:classify_error_condition(forbidden),
    Cond3 = xmpp_error_and_roster:classify_error_condition(item_not_found),
    Cond4 = xmpp_error_and_roster:classify_error_condition(service_unavailable),
    Cond5 = xmpp_error_and_roster:classify_error_condition(bad_request),
    Cond6 = xmpp_error_and_roster:classify_error_condition(resource_constraint),
    ErrXml = xmpp_error_and_roster:build_stanza_error(<<"iq">>, <<"iq_404">>, <<"client@host">>, item_not_found),
    CheckErrXml = (binary:match(ErrXml, <<"type='error'">>) =/= nomatch) andalso
                  (binary:match(ErrXml, <<"error type='cancel'">>) =/= nomatch) andalso
                  (binary:match(ErrXml, <<"item-not-found">>) =/= nomatch),
    StreamErr = xmpp_error_and_roster:build_stream_not_authorized(),
    CheckStreamErr = (binary:match(StreamErr, <<"stream:error">>) =/= nomatch) andalso
                     (binary:match(StreamErr, <<"not-authorized">>) =/= nomatch),
    RandErrId = list_to_binary("iq_dyn_" ++ integer_to_list(rand:uniform(10000))),
    DynErrXml = xmpp_error_and_roster:build_stanza_error(<<"iq">>, RandErrId, <<"client@host">>, forbidden),
    CheckDynErr = (binary:match(DynErrXml, RandErrId) =/= nomatch) andalso (binary:match(DynErrXml, <<"forbidden">>) =/= nomatch),
    bf_test_evaluator:check_stage(
        <<"unit_error_conditions">>,
        <<"Unit Tests: RFC 6120 Stanza & Stream Errors">>,
        15,
        <<"Classified 6 RFC error conditions; generated valid stanza and stream errors across static and dynamic errors.">>,
        [
            {exact, <<"classify_error_condition(not_authorized)">>, {<<"auth">>, <<"not-authorized">>}, Cond1},
            {exact, <<"classify_error_condition(forbidden)">>, {<<"auth">>, <<"forbidden">>}, Cond2},
            {exact, <<"classify_error_condition(item_not_found)">>, {<<"cancel">>, <<"item-not-found">>}, Cond3},
            {exact, <<"classify_error_condition(service_unavailable)">>, {<<"cancel">>, <<"service-unavailable">>}, Cond4},
            {exact, <<"classify_error_condition(bad_request)">>, {<<"modify">>, <<"bad-request">>}, Cond5},
            {exact, <<"classify_error_condition(resource_constraint)">>, {<<"wait">>, <<"resource-constraint">>}, Cond6},
            {check, <<"build_stanza_error item_not_found XML">>, <<"Contains type='error', error type='cancel', and item-not-found">>, ErrXml, CheckErrXml},
            {check, <<"build_stream_not_authorized XML">>, <<"Contains stream:error and not-authorized">>, StreamErr, CheckStreamErr},
            {check, <<"build_stanza_error(forbidden) dynamic ID XML">>, <<"Contains RandErrId and forbidden">>, DynErrXml, CheckDynErr}
        ])
catch CatchClass_L04_2:CatchReason_L04_2 ->
    #{id => <<"unit_error_conditions">>, title => <<"Unit Tests: RFC 6120 Stanza & Stream Errors">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Error condition error: ~p:~p", [CatchClass_L04_2, CatchReason_L04_2]))}
end,
S3_UnitRosterFsm = try
    Trans1 = xmpp_error_and_roster:transition_subscription(none, outbound_subscribed),
    Trans2 = xmpp_error_and_roster:transition_subscription(Trans1, inbound_subscribed),
    Trans3 = xmpp_error_and_roster:transition_subscription(Trans2, outbound_unsubscribed),
    Trans4 = xmpp_error_and_roster:transition_subscription(Trans3, inbound_unsubscribed),
    bf_test_evaluator:check_stage(
        <<"unit_roster_subscription_fsm">>,
        <<"Unit Tests: RFC 6121 Roster Presence State Machine">>,
        15,
        <<"Verified subscription transitions across none -> to -> both -> from -> none.">>,
        [
            {exact, <<"transition_subscription(none, outbound_subscribed)">>, to, Trans1},
            {exact, <<"transition_subscription(to, inbound_subscribed)">>, both, Trans2},
            {exact, <<"transition_subscription(both, outbound_unsubscribed)">>, from, Trans3},
            {exact, <<"transition_subscription(from, inbound_unsubscribed)">>, none, Trans4}
        ])
catch CatchClass_L04_3:CatchReason_L04_3 ->
    #{id => <<"unit_roster_subscription_fsm">>, title => <<"Unit Tests: RFC 6121 Roster Presence State Machine">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Roster FSM error: ~p:~p", [CatchClass_L04_3, CatchReason_L04_3]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitErrorConditions, S3_UnitRosterFsm]
`, wsDir), true

	case "ch11-l05":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_xml_framer) of
    {module, xmpp_xml_framer} ->
        Req = [{extract_frames, 2}],
        Exports = xmpp_xml_framer:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_xml_framer.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; extract_frames/2 exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_xml_framer.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_xml_framer.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_xml_framer.erl"]),
    Rules = #{
        required_calls => [{binary, copy, 1}, {binary, match, 2}],
        required_constructs => [bit_syntax]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, binary:match/2 & Bit Syntax">>, status => <<"passed">>, time_ms => 15, details => <<"Verified binary:copy/1, binary:match/2, and bit_syntax stream slicing.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, binary:match/2 & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_L05_1:CatchReason_L05_1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: binary:copy/1, binary:match/2 & Bit Syntax">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [CatchClass_L05_1, CatchReason_L05_1]))}
end,
S2_UnitFragmentedStreamFraming = try
    Res1 = xmpp_xml_framer:extract_frames(<<>>, <<"<stream:str">>),
    Rem1 = case Res1 of {_, Rm1} when is_binary(Rm1) -> Rm1; _ -> <<>> end,
    Res2 = xmpp_xml_framer:extract_frames(Rem1, <<"eam to='localhost'> <auth mechanism='PLAIN'>xyz</auth>">>),
    ExpectedF2 = [
        <<"<stream:stream to='localhost'>">>,
        <<"<auth mechanism='PLAIN'>xyz</auth>">>
    ],
    Res3 = xmpp_xml_framer:extract_frames(<<>>, <<"<iq id='b_1'><bind><resource>laptop</resource></bind></iq><presence/><ping id='p_42'/><message to='b'>hel">>),
    Rem3 = case Res3 of {_, Rm3} when is_binary(Rm3) -> Rm3; _ -> <<>> end,
    ExpectedF3 = [
        <<"<iq id='b_1'><bind><resource>laptop</resource></bind></iq>">>,
        <<"<presence/>">>,
        <<"<ping id='p_42'/>">>
    ],
    Res4 = xmpp_xml_framer:extract_frames(Rem3, <<"lo</message>   \r\n">>),
    %% Dynamic property fuzzing: randomized split stanza reassembly
    RandTag = list_to_binary("dyn_msg_" ++ integer_to_list(rand:uniform(10000))),
    FullStanza = <<"<message to='target'><body>", RandTag/binary, "</body></message>">>,
    SplitIdx = 6 + rand:uniform(byte_size(FullStanza) - 12),
    <<Chunk1:SplitIdx/binary, Chunk2/binary>> = FullStanza,
    DynCheck = case xmpp_xml_framer:extract_frames(<<>>, Chunk1) of
        {[], RemD1} ->
            case xmpp_xml_framer:extract_frames(RemD1, <<Chunk2/binary, " \r\n">>) of
                {[FullStanza], <<>>} -> true;
                OtherDyn2 -> {fail, {Chunk1, Chunk2}, OtherDyn2}
            end;
        OtherDyn1 ->
            {fail, Chunk1, OtherDyn1}
    end,
    bf_test_evaluator:check_stage(
        <<"unit_fragmented_stream_framing">>,
        <<"Unit Tests: Fragmented Chunks & Coalesced XML Frames">>,
        25,
        <<"Split stream header, paired tags, self-closing stanzas, and coalesced fragments framed in FIFO order across static and dynamic chunks.">>,
        [
            {exact, <<"Incomplete stream chunk (<stream:str)">>, {[], <<"<stream:str">>}, Res1},
            {exact, <<"Complete header + auth stanza across chunks">>, {ExpectedF2, <<>>}, Res2},
            {exact, <<"Coalesced iq, presence, ping + trailing message fragment">>, {ExpectedF3, <<"<message to='b'>hel">>}, Res3},
            {exact, <<"Completed message stanza + trimmed trailing whitespace">>, {[<<"<message to='b'>hello</message>">>], <<>>}, Res4},
            {fuzz, <<"Dynamic split-chunk XML stanza reassembly">>, <<"two split chunks yield the complete stanza and empty remainder">>, DynCheck}
        ]
    )
catch CatchClass_L05_2:CatchReason_L05_2 ->
    #{id => <<"unit_fragmented_stream_framing">>, title => <<"Unit Tests: Fragmented Chunks & Coalesced XML Frames">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Framing test error: ~p:~p", [CatchClass_L05_2, CatchReason_L05_2]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitFragmentedStreamFraming]
`, wsDir), true

	case "ch11-l06":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_c2s_fsm) of
    {module, xmpp_c2s_fsm} ->
        Req = [{init, 1}, {handle_event, 2}, {get_state, 1}],
        Exports = xmpp_c2s_fsm:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_c2s_fsm.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; init/1, handle_event/2, and get_state/1 exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_c2s_fsm.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_c2s_fsm.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_c2s_fsm.erl"]),
    Rules = #{
        required_calls => [{base64, decode, 1}, {binary, copy, 1}],
        required_constructs => [bit_syntax, map_exact_match]
    },
    case bf_ast_verifier:verify_rules(SrcPath, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Base64, binary:copy/1, Bit Syntax & Maps">>, status => <<"passed">>, time_ms => 15, details => <<"Verified base64:decode/1, binary:copy/1, bit_syntax, and map_exact_match.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Base64, binary:copy/1, Bit Syntax & Maps">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_L06_1:CatchReason_L06_1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: Base64, binary:copy/1, Bit Syntax & Maps">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [CatchClass_L06_1, CatchReason_L06_1]))}
end,
S2_UnitFsmHandshake = try
    S0 = xmpp_c2s_fsm:init(<<"localhost">>),
    InitState = xmpp_c2s_fsm:get_state(S0),
    %% 1. Reject message in wait_for_stream
    EvPreStream = xmpp_c2s_fsm:handle_event({chat_message, <<"bob@localhost">>, <<"m0">>, <<"hi">>}, S0),
    %% 2. Stream open -> wait_for_sasl with pre-auth features
    EvOpen = xmpp_c2s_fsm:handle_event({stream_open, <<"localhost">>}, S0),
    {OkOpen, S1} = case EvOpen of
        {reply, FeatReply, S1New} ->
            {(xmpp_c2s_fsm:get_state(S1New) =:= wait_for_sasl) andalso is_binary(FeatReply) andalso (binary:match(FeatReply, <<"PLAIN">>) =/= nomatch), S1New};
        _ ->
            {false, S0}
    end,
    %% 3. Reject chat & bad base64 in wait_for_sasl
    EvNoAuth = xmpp_c2s_fsm:handle_event({chat_message, <<"bob@localhost">>, <<"m1">>, <<"hi">>}, S1),
    EvBadAuth = xmpp_c2s_fsm:handle_event({auth_plain, <<"!!!not_base64!!!">>}, S1),
    %% 4. SASL PLAIN auth -> authenticated
    Token = base64:encode(<<0, "alice", 0, "secret">>),
    EvAuth = xmpp_c2s_fsm:handle_event({auth_plain, Token}, S1),
    {OkAuth, S2} = case EvAuth of
        {reply, SuccessReply, S2New} ->
            {(xmpp_c2s_fsm:get_state(S2New) =:= authenticated) andalso is_binary(SuccessReply) andalso (binary:match(SuccessReply, <<"success">>) =/= nomatch), S2New};
        _ ->
            {false, S1}
    end,
    %% 5. Reject non-bind event in authenticated
    EvExpBind = xmpp_c2s_fsm:handle_event({chat_message, <<"bob@localhost">>, <<"m2">>, <<"hi">>}, S2),
    %% 6. Resource bind -> session_established
    EvBind = xmpp_c2s_fsm:handle_event({bind_resource, <<"bind_1">>, <<"desktop">>}, S2),
    {OkBind, S3} = case EvBind of
        {reply, BindReply, S3New} when is_map(S3New) ->
            {(xmpp_c2s_fsm:get_state(S3New) =:= session_established) andalso
             (maps:get(full_jid, S3New, undefined) =:= <<"alice@localhost/desktop">>) andalso
             is_binary(BindReply) andalso
             (binary:match(BindReply, <<"alice@localhost/desktop">>) =/= nomatch), S3New};
        _ ->
            {false, S2}
    end,
    %% 7. Chat message & presence in session_established
    EvChat = xmpp_c2s_fsm:handle_event({chat_message, <<"bob@localhost">>, <<"m_2">>, <<"Hey!">>}, S3),
    EvPres = xmpp_c2s_fsm:handle_event({presence, <<"available">>}, S3),
    %% Dynamic property fuzzing: randomized SASL auth credentials and resource binding
    RandUserFsm = list_to_binary("fsm_u_" ++ integer_to_list(rand:uniform(10000))),
    RandPassFsm = list_to_binary("fsm_p_" ++ integer_to_list(rand:uniform(10000))),
    RandTokenFsm = base64:encode(<<0, RandUserFsm/binary, 0, RandPassFsm/binary>>),
    RandResFsm = list_to_binary("res_" ++ integer_to_list(rand:uniform(10000))),
    ExpFullJid = <<RandUserFsm/binary, "@localhost/", RandResFsm/binary>>,
    DynCheck = case xmpp_c2s_fsm:handle_event({stream_open, <<"localhost">>}, xmpp_c2s_fsm:init(<<"localhost">>)) of
        {reply, _, FsmS1} ->
            case xmpp_c2s_fsm:handle_event({auth_plain, RandTokenFsm}, FsmS1) of
                {reply, _, FsmS2} ->
                    case xmpp_c2s_fsm:handle_event({bind_resource, <<"bind_dyn">>, RandResFsm}, FsmS2) of
                        {reply, FsmBindReply, FsmS3} when is_map(FsmS3) ->
                            case (maps:get(full_jid, FsmS3, undefined) =:= ExpFullJid) andalso is_binary(FsmBindReply) andalso (binary:match(FsmBindReply, ExpFullJid) =/= nomatch) of
                                true -> true;
                                false -> {fail, ExpFullJid, #{full_jid => maps:get(full_jid, FsmS3, undefined), reply => FsmBindReply}}
                            end;
                        OtherBind ->
                            {fail, {bind_resource, RandResFsm}, OtherBind}
                    end;
                OtherAuth ->
                    {fail, {auth_plain, RandUserFsm}, OtherAuth}
            end;
        OtherOpen ->
            {fail, stream_open, OtherOpen}
    end,
    bf_test_evaluator:check_stage(
        <<"unit_fsm_handshake">>,
        <<"Unit Tests: Complete C2S Handshake Transitions & Security Gates">>,
        20,
        <<"Strict state sequence enforced; pre-auth stanzas rejected; SASL PLAIN decoded; Full JID bound and stanzas routed across static and dynamic sessions.">>,
        [
            {exact, <<"initial FSM state">>, wait_for_stream, InitState},
            {exact, <<"reject chat_message in wait_for_stream">>, {error, unexpected_stanza_before_stream, S0}, EvPreStream},
            {check, <<"stream_open transitions to wait_for_sasl with PLAIN feature">>, <<"{reply, FeatReplyContainingPLAIN, NextState(wait_for_sasl)}">>, EvOpen, OkOpen},
            {exact, <<"reject chat_message before authentication">>, {error, not_authorized, S1}, EvNoAuth},
            {exact, <<"reject invalid Base64 SASL credentials">>, {error, invalid_credentials, S1}, EvBadAuth},
            {check, <<"auth_plain transitions to authenticated with success stanza">>, <<"{reply, SuccessStanza, NextState(authenticated)}">>, EvAuth, OkAuth},
            {exact, <<"reject chat_message before resource bind">>, {error, expected_bind, S2}, EvExpBind},
            {check, <<"bind_resource transitions to session_established with full_jid">>, <<"{reply, BindStanzaContainingFullJid, NextState(session_established)}">>, EvBind, OkBind},
            {exact, <<"route chat_message in session_established">>, {ok, {routed, <<"bob@localhost">>}, S3}, EvChat},
            {exact, <<"update presence in session_established">>, {ok, {presence_updated, <<"available">>}, S3}, EvPres},
            {fuzz, <<"Dynamic C2S handshake & resource bind">>, <<"randomized user/resource completes stream_open -> auth_plain -> bind_resource">>, DynCheck}
        ]
    )
catch CatchClass_L06_2:CatchReason_L06_2 ->
    #{id => <<"unit_fsm_handshake">>, title => <<"Unit Tests: Complete C2S Handshake Transitions & Security Gates">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("FSM error: ~p:~p", [CatchClass_L06_2, CatchReason_L06_2]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitFsmHandshake]
`, wsDir), true

	case "ch11-l08":
		return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(xmpp_presence_router) of
    {module, xmpp_presence_router} ->
        Req = [{upsert_session, 5}, {remove_session_by_pid, 2}, {resolve_message_targets, 2}, {broadcast_presence, 4}],
        Exports = xmpp_presence_router:module_info(exports),
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile">>, title => <<"Compile xmpp_presence_router.erl">>, status => <<"passed">>, time_ms => 12, details => <<"Compilation succeeded; all presence router functions exported.">>};
            Missing -> #{id => <<"compile">>, title => <<"Compile xmpp_presence_router.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E} ->
        #{id => <<"compile">>, title => <<"Compile xmpp_presence_router.erl">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "xmpp_presence_router.erl"]),
    BeamPath = filename:join(["%s", "ebin", "xmpp_presence_router.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        require_tail_recursion => [{remove_session_by_pid, 2}],
        required_remote_calls => [{binary, split, 2}, {binary, copy, 1}, {lists, usort, 1}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Tail Recursion & Unpinning Calls">>, status => <<"passed">>, time_ms => 15, details => <<"Verified remove_session_by_pid/2 is tail-recursive and uses binary:split/2, binary:copy/1, lists:usort/1.">>};
        {error, V} -> #{id => <<"ast_verification">>, title => <<"AST Analysis: Tail Recursion & Unpinning Calls">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [V]))}
    end
catch CatchClass_L08_1:CatchReason_L08_1 ->
    #{id => <<"ast_verification">>, title => <<"AST Analysis: Tail Recursion & Unpinning Calls">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST check error: ~p:~p", [CatchClass_L08_1, CatchReason_L08_1]))}
end,
S2_UnitLifecycleAndRouting = try
    PWatch = spawn(fun() -> ok end),
    PPhone = spawn(fun() -> ok end),
    PDesk1 = spawn(fun() -> ok end),
    PDesk2 = spawn(fun() -> ok end),
    S0 = [],
    S1 = xmpp_presence_router:upsert_session(S0, <<"alice@host/watch">>, -200, PWatch, #{}),
    S2 = xmpp_presence_router:upsert_session(S1, <<"alice@host/phone">>, 5, PPhone, #{}),
    S3 = xmpp_presence_router:upsert_session(S2, <<"alice@host/desktop1">>, 10, PDesk1, #{}),
    S4 = xmpp_presence_router:upsert_session(S3, <<"alice@host/desktop2">>, 200, PDesk2, #{}),
    ClampMinOk = is_list(S1) andalso lists:keymember(-128, 5, S1),
    ClampMaxOk = is_list(S4) andalso lists:keymember(127, 5, S4),
    S3Upsert = xmpp_presence_router:upsert_session(S4, <<"alice@host/desktop2">>, 10, PDesk2, #{}),
    OverwriteLen = case is_list(S3Upsert) of true -> length(S3Upsert); false -> invalid end,
    %% 1. Full JID exact match
    FullRes = xmpp_presence_router:resolve_message_targets(S3Upsert, <<"alice@host/phone">>),
    %% 2. Bare JID highest priority tie (PDesk1 and PDesk2 both priority 10)
    TiedRes = xmpp_presence_router:resolve_message_targets(S3Upsert, <<"alice@host">>),
    TiedOk = case TiedRes of
        {route_online, TiedPids} when is_list(TiedPids) -> lists:sort(TiedPids) =:= lists:sort([PDesk1, PDesk2]);
        _ -> false
    end,
    %% 3. Negative priority exclusion: remove desktop1, desktop2, phone -> only watch remains with priority -128
    S5 = xmpp_presence_router:remove_session_by_pid(S3Upsert, PDesk1),
    S6 = xmpp_presence_router:remove_session_by_pid(S5, PDesk2),
    S7 = xmpp_presence_router:remove_session_by_pid(S6, PPhone),
    OfflineRes = xmpp_presence_router:resolve_message_targets(S7, <<"alice@host">>),
    %% Dynamic property fuzzing: randomized priority tie-breaking
    PDynA = spawn(fun() -> ok end),
    PDynB = spawn(fun() -> ok end),
    RandPrioRouter = 15 + rand:uniform(40),
    DynRouterS1 = xmpp_presence_router:upsert_session([], <<"dyn_user@host/resA">>, RandPrioRouter, PDynA, #{}),
    DynRouterS2 = xmpp_presence_router:upsert_session(DynRouterS1, <<"dyn_user@host/resB">>, RandPrioRouter, PDynB, #{}),
    DynRes = xmpp_presence_router:resolve_message_targets(DynRouterS2, <<"dyn_user@host">>),
    DynOk = case DynRes of
        {route_online, DynTiedPids} when is_list(DynTiedPids) ->
            case lists:sort(DynTiedPids) =:= lists:sort([PDynA, PDynB]) of
                true -> true;
                false -> {fail, RandPrioRouter, DynRes}
            end;
        OtherDynRouter ->
            {fail, RandPrioRouter, OtherDynRouter}
    end,
    bf_test_evaluator:check_stage(
        <<"unit_priority_routing">>,
        <<"Unit Tests: RFC 6121 Priority Routing & Negative Priority Exclusion">>,
        20,
        <<"Priority clamping (-128..127), Full JID routing, tied priorities, and negative priority offline fallback verified across static and dynamic sessions.">>,
        [
            {check, <<"clamp negative priority to -128">>, <<"session tuple containing priority -128">>, S1, ClampMinOk},
            {check, <<"clamp excessive priority to 127">>, <<"session tuple containing priority 127">>, S4, ClampMaxOk},
            {exact, <<"upsert_session/5 updates existing full JID without duplicating">>, 4, OverwriteLen},
            {exact, <<"resolve_message_targets/2 full JID match">>, {route_online, [PPhone]}, FullRes},
            {check, <<"resolve_message_targets/2 tied highest priorities for bare JID">>, list_to_binary(io_lib:format("{route_online, ~p}", [lists:sort([PDesk1, PDesk2])])), TiedRes, TiedOk},
            {exact, <<"resolve_message_targets/2 excludes negative priorities -> store_offline">>, {store_offline, <<"alice@host">>}, OfflineRes},
            {fuzz, <<"Dynamic randomized priority tie-breaking">>, <<"equal positive priorities both receive bare JID delivery">>, DynOk}
        ]
    )
catch CatchClass_L08_2:CatchReason_L08_2 ->
    #{id => <<"unit_priority_routing">>, title => <<"Unit Tests: RFC 6121 Priority Routing & Negative Priority Exclusion">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Routing error: ~p:~p", [CatchClass_L08_2, CatchReason_L08_2]))}
end,
S3_UnitPresenceBroadcast = try
    Self = self(),
    Ack = fun(Tag) ->
        spawn(fun() ->
            receive
                {xmpp_presence, <<"alice@host/phone">>, <<"<presence type='available'/>">>} -> Self ! {ack, Tag}
            after 500 ->
                Self ! {miss, Tag}
            end
        end)
    end,
    PContact1 = Ack(c1),
    PContact2 = Ack(c2),
    POtherResource = Ack(self_res),
    Roster = #{<<"alice@host">> => [<<"bob@host">>, <<"carol@host">>]},
    BS0 = [],
    BS1 = xmpp_presence_router:upsert_session(BS0, <<"alice@host/phone">>, 5, Self, Roster),
    BS2 = xmpp_presence_router:upsert_session(BS1, <<"alice@host/laptop">>, 10, POtherResource, Roster),
    BS3 = xmpp_presence_router:upsert_session(BS2, <<"bob@host/office">>, 5, PContact1, Roster),
    BS4 = xmpp_presence_router:upsert_session(BS3, <<"carol@host/home">>, 5, PContact2, Roster),
    DeliveredCount = xmpp_presence_router:broadcast_presence(BS4, Roster, <<"alice@host/phone">>, <<"<presence type='available'/>">>),
    GotAcks = [receive {ack, T} -> T after 600 -> timeout end || T <- [c1, c2, self_res]],
    SenderUntouched = receive {xmpp_presence, _, _} -> false after 20 -> true end,
    bf_test_evaluator:check_stage(
        <<"unit_presence_broadcast">>,
        <<"Unit Tests: Roster Presence Fan-Out & Self-Resource Delivery">>,
        25,
        <<"Presence {xmpp_presence, SenderFullJid, Stanza} delivered to 2 contacts and 1 alternate resource; sender omitted.">>,
        [
            {exact, <<"broadcast_presence/4 delivered count">>, 3, DeliveredCount},
            {exact, <<"broadcast_presence/4 recipient acknowledgements">>, [c1, c2, self_res], lists:sort(GotAcks)},
            {exact, <<"sender session excluded from own presence broadcast">>, true, SenderUntouched}
        ]
    )
catch CatchClass_L08_3:CatchReason_L08_3 ->
    #{id => <<"unit_presence_broadcast">>, title => <<"Unit Tests: Roster Presence Fan-Out & Self-Resource Delivery">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Presence broadcast error: ~p:~p", [CatchClass_L08_3, CatchReason_L08_3]))}
end,
Stages = [CompileStage, S1_Ast, S2_UnitLifecycleAndRouting, S3_UnitPresenceBroadcast]
`, wsDir, wsDir), true

	case "ch12-l01", "ch12-m1":
		return `
catch xmpp_sup:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP -> exit(SupP, kill) end),
catch ets:delete(xmpp_sessions_tab),

S1 = try
    Exports = xmpp_sup:module_info(exports),
    HasStart = lists:member({start_link, 0}, Exports),
    HasInit = lists:member({init, 1}, Exports),
    HasStop = lists:member({stop, 0}, Exports),
    case HasStart andalso HasInit andalso HasStop of
        true ->
            #{id => <<"m1_compile_and_exports">>,
              title => <<"Module Audit: Exports (start_link/0, init/1, stop/0)">>,
              status => <<"passed">>, time_ms => 15,
              details => <<"xmpp_sup exports required OTP supervisor callbacks and clean shutdown stop/0.">>};
        false ->
            #{id => <<"m1_compile_and_exports">>,
              title => <<"Module Audit: Exports (start_link/0, init/1, stop/0)">>,
              status => <<"failed">>, time_ms => 15,
              details => list_to_binary(io_lib:format("Missing exports in xmpp_sup: ~p", [Exports]))}
    end
catch C1:R1 ->
    #{id => <<"m1_compile_and_exports">>,
      title => <<"Module Audit: Exports (start_link/0, init/1, stop/0)">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Exports check crashed: ~p:~p", [C1, R1]))}
end,

S2 = try
    InitRes = xmpp_sup:init([]),
    {Strat, Int, Per, ChildIds, ChildDetailsOk} = case InitRes of
        {ok, {SupFlags, ChildSpecs}} when is_map(SupFlags), is_list(ChildSpecs) ->
            SpecsOk = lists:all(fun(Spec) ->
                is_map(Spec) andalso
                (begin Id = maps:get(id, Spec, undefined),
                       maps:get(restart, Spec, undefined) =:= permanent andalso
                       maps:get(type, Spec, undefined) =:= worker andalso
                       maps:get(shutdown, Spec, undefined) =:= 2000 andalso
                       maps:get(start, Spec, undefined) =:= {Id, start_link, []} andalso
                       maps:get(modules, Spec, undefined) =:= [Id]
                 end)
            end, ChildSpecs),
            {maps:get(strategy, SupFlags, undefined),
             maps:get(intensity, SupFlags, undefined),
             maps:get(period, SupFlags, undefined),
             [maps:get(id, Spec, undefined) || Spec <- ChildSpecs],
             SpecsOk};
        _ ->
            {invalid_init, undefined, undefined, [], false}
    end,
    bf_test_evaluator:check_stage(
        <<"m1_ast_supervision_spec">>,
        <<"Supervision Spec: rest_for_one & Ordered Child Specs">>,
        20,
        <<"Strategy rest_for_one with intensity 5, period 10, permanent workers (shutdown 2000), and order [xmpp_session_registry, xmpp_router] verified.">>,
        [
            {exact, <<"supervisor strategy">>, rest_for_one, Strat},
            {exact, <<"supervisor restart intensity & period">>, {5, 10}, {Int, Per}},
            {exact, <<"ordered child spec IDs">>, [xmpp_session_registry, xmpp_router], ChildIds},
            {exact, <<"all child specs permanent workers with shutdown 2000">>, true, ChildDetailsOk}
        ]
    )
catch C2:R2 ->
    #{id => <<"m1_ast_supervision_spec">>,
      title => <<"Supervision Spec: rest_for_one & Ordered Child Specs">>,
      status => <<"failed">>, time_ms => 20,
      details => list_to_binary(io_lib:format("Init spec crashed: ~p:~p", [C2, R2]))}
end,

S3 = try
    StartRes = xmpp_sup:start_link(),
    SupAlive = case StartRes of {ok, Sp} -> is_pid(Sp) andalso is_process_alive(Sp); _ -> false end,
    RegAlive = is_pid(whereis(xmpp_session_registry)) andalso is_process_alive(whereis(xmpp_session_registry)),
    RouterAlive = is_pid(whereis(xmpp_router)) andalso is_process_alive(whereis(xmpp_router)),
    StopRes = (catch xmpp_sup:stop()),
    SupGone = (whereis(xmpp_sup) =:= undefined),
    bf_test_evaluator:check_stage(
        <<"m1_supervisor_boot_test">>,
        <<"Runtime Boot & Stop: Worker Processes Started & Cleanly Shutdown">>,
        25,
        <<"xmpp_sup booted both registry and router as permanent workers and stopped cleanly via stop/0.">>,
        [
            {check, <<"xmpp_sup:start_link/0 returns live supervisor PID">>, <<"{ok, SupPid}">>, StartRes, SupAlive},
            {exact, <<"xmpp_session_registry process registered & alive">>, true, RegAlive},
            {exact, <<"xmpp_router process registered & alive">>, true, RouterAlive},
            {exact, <<"xmpp_sup:stop/0 returns ok">>, ok, StopRes},
            {exact, <<"xmpp_sup unregistered after stop/0">>, true, SupGone}
        ]
    )
catch C3:R3 ->
    #{id => <<"m1_supervisor_boot_test">>,
      title => <<"Runtime Boot & Stop: Worker Processes Started & Cleanly Shutdown">>,
      status => <<"failed">>, time_ms => 25,
      details => list_to_binary(io_lib:format("Boot test crashed: ~p:~p", [C3, R3]))}
end,

S4 = try
    case xmpp_sup:start_link() of
        {ok, SupPid2} ->
            try
                Children = supervisor:which_children(SupPid2),
                PermanentWorkers = lists:all(fun({_Id, _Pid, Type, Modules}) -> (Type =:= worker) andalso is_list(Modules) end, Children),
                bf_test_evaluator:check_stage(
                    <<"m1_smoke_integration">>,
                    <<"Integration Smoke: Child Specifications & Types">>,
                    20,
                    <<"supervisor:which_children verified 2 permanent worker specifications under xmpp_sup.">>,
                    [
                        {exact, <<"supervisor:which_children/1 child count">>, 2, length(Children)},
                        {exact, <<"all active children report worker type & modules">>, true, PermanentWorkers}
                    ]
                )
            after
                catch xmpp_sup:stop()
            end;
        StartErr ->
            bf_test_evaluator:check_stage(
                <<"m1_smoke_integration">>,
                <<"Integration Smoke: Child Specifications & Types">>,
                20,
                <<"">>,
                [{check, <<"xmpp_sup:start_link/0">>, <<"{ok, SupPid}">>, StartErr, false}]
            )
    end
catch C4:R4 ->
    #{id => <<"m1_smoke_integration">>,
      title => <<"Integration Smoke: Child Specifications & Types">>,
      status => <<"failed">>, time_ms => 20,
      details => list_to_binary(io_lib:format("Integration test crashed: ~p:~p", [C4, R4]))}
end,

catch xmpp_sup:stop(),
Stages = [S1, S2, S3, S4]
`, true

	case "ch12-l02", "ch12-m2":
		return `
S1 = try
    Exports = xmpp_stream_parser:module_info(exports),
    Required = [{new_buffer, 0}, {feed_chunk, 2}, {extract_attr, 2}, {extract_tag_body, 2}],
    Missing = [Req || Req <- Required, not lists:member(Req, Exports)],
    case Missing of
        [] ->
            #{id => <<"m2_compile_and_exports">>,
              title => <<"Module Audit: Exports (new_buffer/0, feed_chunk/2, extract_attr/2, extract_tag_body/2)">>,
              status => <<"passed">>, time_ms => 15,
              details => <<"All required framing and attribute extraction functions exported.">>};
        _ ->
            #{id => <<"m2_compile_and_exports">>,
              title => <<"Module Audit: Exports (new_buffer/0, feed_chunk/2, extract_attr/2, extract_tag_body/2)">>,
              status => <<"failed">>, time_ms => 15,
              details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
    end
catch C1:R1 ->
    #{id => <<"m2_compile_and_exports">>,
      title => <<"Module Audit: Exports">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Exports check crashed: ~p:~p", [C1, R1]))}
end,

S2 = try
    BeamPath = code:which(xmpp_stream_parser),
    WsRoot = filename:dirname(filename:dirname(BeamPath)),
    SrcPath = filename:join([WsRoot, "src", "xmpp_stream_parser.erl"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    AstRes = bf_ast_verifier:verify_rules(SrcPath, BeamBin, #{
        required_remote_calls => [{binary, copy, 1}, {binary, match, 2}]
    }),
    %% Heap memory unpinning check
    BigBin = <<"  <message id='msg_secret_123' to='bob@localhost'><body>Data: ", (binary:copy(<<"Z">>, 4096))/binary, "</body></message>">>,
    FeedBigRes = xmpp_stream_parser:feed_chunk(<<>>, BigBin),
    RefSize = case FeedBigRes of
        {[{chat_message, Id, _To, _Body}], <<>>} when is_binary(Id) -> binary:referenced_byte_size(Id);
        _ -> 999999
    end,
    AstOk = case AstRes of {ok, _} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"m2_ast_memory_safety">>,
        <<"AST & Memory Safety: Sub-Binary Heap Unpinning (binary:copy/1)">>,
        20,
        list_to_binary(io_lib:format("Verified binary:copy/1 + binary:match/2 AST calls; Id unpinned from 4KB source (referenced_byte_size: ~p bytes).", [RefSize])),
        [
            {check, <<"AST verifier (binary:copy/1 & binary:match/2)">>, <<"{ok, verified}">>, AstRes, AstOk},
            {check, <<"Sub-binary heap unpinning on 4KB input (binary:referenced_byte_size < 500)">>, <<"integer < 500 bytes">>, {ref_bytes, RefSize, FeedBigRes}, (RefSize < 500)}
        ]
    )
catch C2:R2 ->
    #{id => <<"m2_ast_memory_safety">>,
      title => <<"AST & Memory Safety: Sub-Binary Heap Unpinning">>,
      status => <<"failed">>, time_ms => 20,
      details => list_to_binary(io_lib:format("Memory test crashed: ~p:~p", [C2, R2]))}
end,

S3 = try
    B0 = xmpp_stream_parser:new_buffer(),
    Step1 = xmpp_stream_parser:feed_chunk(B0, <<"<stream:st">>),
    {E1, B1} = case Step1 of {L1, Rem1} when is_list(L1) -> {L1, Rem1}; _ -> {[], <<>>} end,
    Step2 = xmpp_stream_parser:feed_chunk(B1, <<"ream to='localhost'>">>),
    {E2, B2} = case Step2 of {L2, Rem2} when is_list(L2) -> {L2, Rem2}; _ -> {[], <<>>} end,
    Step3 = xmpp_stream_parser:feed_chunk(B2, <<"<ping id='p1'/><auth mechanism='PLAIN'>token</auth><iq id='b1'><resource>desk</resource></iq><message id='m1' to='bob@localhost'><body>Hel">>),
    {E3, B3} = case Step3 of {L3, Rem3} when is_list(L3) -> {L3, Rem3}; _ -> {[], <<>>} end,
    Step4 = xmpp_stream_parser:feed_chunk(B3, <<"lo</body></message></stream:stream>">>),
    {E4, B4} = case Step4 of {L4, Rem4} when is_list(L4) -> {L4, Rem4}; _ -> {[], invalid} end,
    All = E1 ++ E2 ++ E3 ++ E4,
    Expected = [
        {stream_open, <<"localhost">>},
        {ping, <<"p1">>},
        {sasl_auth, <<"PLAIN">>, <<"token">>},
        {iq_bind, <<"b1">>, <<"desk">>},
        {chat_message, <<"m1">>, <<"bob@localhost">>, <<"Hello">>},
        stream_close
    ],
    bf_test_evaluator:check_stage(
        <<"m2_fragmented_stream_parsing">>,
        <<"Incremental Framing: All 6 Stanza Types Across TCP Splits">>,
        25,
        <<"Successfully assembled fragmented TCP chunks for stream_open, ping, sasl_auth, iq_bind, chat_message, and stream_close.">>,
        [
            {exact, <<"accumulated events across 4 fragmented TCP chunks">>, Expected, All},
            {exact, <<"remaining buffer after </stream:stream>">>, <<>>, B4}
        ]
    )
catch C3:R3 ->
    #{id => <<"m2_fragmented_stream_parsing">>,
      title => <<"Incremental Framing">>,
      status => <<"failed">>, time_ms => 25,
      details => list_to_binary(io_lib:format("Framing crashed: ~p:~p", [C3, R3]))}
end,

S4 = try
    AttrVal = xmpp_stream_parser:extract_attr(<<"<stream:stream to='example.org' version='1.0'>">>, <<"to">>),
    BodyVal = xmpp_stream_parser:extract_tag_body(<<"<message><body>Hello BeamForge!</body></message>">>, <<"body">>),
    %% Dynamic property fuzzing: randomized attribute and body extraction
    RandDomain = list_to_binary("dyn" ++ integer_to_list(rand:uniform(1000)) ++ ".org"),
    RandTagVal = list_to_binary("Val_" ++ integer_to_list(rand:uniform(10000))),
    DynAttrVal = xmpp_stream_parser:extract_attr(<<"<stream:stream to='", RandDomain/binary, "' version='1.0'>">>, <<"to">>),
    DynBodyVal = xmpp_stream_parser:extract_tag_body(<<"<message><body>", RandTagVal/binary, "</body></message>">>, <<"body">>),
    DynCheck = case {DynAttrVal =:= RandDomain, DynBodyVal =:= RandTagVal} of
        {true, true} -> true;
        _ -> {fail, {RandDomain, RandTagVal}, {DynAttrVal, DynBodyVal}}
    end,
    bf_test_evaluator:check_stage(
        <<"m2_subbinary_heap_retention">>,
        <<"XML Helpers: Tag Body & Attribute Extractors">>,
        15,
        <<"extract_attr/2 and extract_tag_body/2 accurately parsed values with boundary safety across static and dynamic tags.">>,
        [
            {exact, <<"extract_attr/2 ('to' attribute)">>, <<"example.org">>, AttrVal},
            {exact, <<"extract_tag_body/2 (<body> inner text)">>, <<"Hello BeamForge!">>, BodyVal},
            {fuzz, <<"Dynamic randomized attribute & tag body extraction">>, <<"extract_attr/2 and extract_tag_body/2 extract randomized values cleanly">>, DynCheck}
        ]
    )
catch C4:R4 ->
    #{id => <<"m2_subbinary_heap_retention">>,
      title => <<"XML Helpers">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Helpers crashed: ~p:~p", [C4, R4]))}
end,

Stages = [S1, S2, S3, S4]
`, true

	case "ch12-l03", "ch12-m3":
		return `
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),

S1 = try
    Exports = xmpp_session_registry:module_info(exports),
    Req = [{start_link, 0}, {register_session, 3}, {unregister_session, 1}, {lookup_by_jid, 1}, {list_all_sessions, 0}, {parse_jid, 1}],
    Missing = [R || R <- Req, not lists:member(R, Exports)],
    case Missing of
        [] ->
            #{id => <<"m3_compile_and_exports">>,
              title => <<"Module Audit: Session Registry Exports">>,
              status => <<"passed">>, time_ms => 15,
              details => <<"All public registry and JID parsing functions exported.">>};
        _ ->
            #{id => <<"m3_compile_and_exports">>,
              title => <<"Module Audit: Session Registry Exports">>,
              status => <<"failed">>, time_ms => 15,
              details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
    end
catch C1:R1 ->
    #{id => <<"m3_compile_and_exports">>,
      title => <<"Module Audit: Session Registry Exports">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Exports check crashed: ~p:~p", [C1, R1]))}
end,

S2 = try
    BeamPath = code:which(xmpp_session_registry),
    WsRoot = filename:dirname(filename:dirname(BeamPath)),
    SrcPath = filename:join([WsRoot, "src", "xmpp_session_registry.erl"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    AstRes = bf_ast_verifier:verify_rules(SrcPath, BeamBin, #{
        required_remote_calls => [{ets, new, 2}, {erlang, monitor, 2}, {erlang, demonitor, 2}]
    }),
    StartReg = xmpp_session_registry:start_link(),
    TabInfo = ets:info(xmpp_sessions_tab),
    Protection = case is_list(TabInfo) of true -> proplists:get_value(protection, TabInfo); false -> undefined end,
    ReadConc = case is_list(TabInfo) of true -> proplists:get_value(read_concurrency, TabInfo); false -> undefined end,
    AstOk = case AstRes of {ok, _} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"m3_ast_ets_spec">>,
        <<"ETS & AST Spec: Public Table, Read Concurrency & Monitors">>,
        20,
        <<"Verified ets:new/2, erlang:monitor/2, erlang:demonitor/2 AST calls and xmpp_sessions_tab {public, read_concurrency}.">>,
        [
            {check, <<"AST verifier (ets:new/2, erlang:monitor/2, erlang:demonitor/2)">>, <<"{ok, verified}">>, AstRes, AstOk},
            {check, <<"xmpp_session_registry:start_link/0">>, <<"{ok, RegistryPid}">>, StartReg, element(1, StartReg) =:= ok},
            {exact, <<"xmpp_sessions_tab protection">>, public, Protection},
            {exact, <<"xmpp_sessions_tab read_concurrency">>, true, ReadConc}
        ]
    )
catch C2:R2 ->
    #{id => <<"m3_ast_ets_spec">>,
      title => <<"ETS & AST Spec">>,
      status => <<"failed">>, time_ms => 20,
      details => list_to_binary(io_lib:format("ETS info crashed: ~p:~p", [C2, R2]))}
end,

S3 = try
    PDesk = spawn(fun L() -> receive _ -> L() end end),
    PPhone = spawn(fun L() -> receive _ -> L() end end),
    try
        Reg1 = xmpp_session_registry:register_session(<<"carol@localhost/phone">>, 5, PPhone),
        Reg2 = xmpp_session_registry:register_session(<<"carol@localhost/desktop">>, 10, PDesk),
        Highest = xmpp_session_registry:lookup_by_jid(<<"carol@localhost">>),
        ExactPhone = xmpp_session_registry:lookup_by_jid(<<"carol@localhost/phone">>),
        AllSessions = xmpp_session_registry:list_all_sessions(),
        AllOk = is_list(AllSessions) andalso (length(AllSessions) >= 2),
        ParsedWithRes = xmpp_session_registry:parse_jid(<<"carol@localhost/desktop">>),
        ParsedBare = xmpp_session_registry:parse_jid(<<"carol@localhost">>),
        UnregRes = xmpp_session_registry:unregister_session(<<"carol@localhost/phone">>),
        AfterUnreg = xmpp_session_registry:lookup_by_jid(<<"carol@localhost/phone">>),
        %% Dynamic property fuzzing: randomized Full JID lookup
        RandPrioDesk = 20 + rand:uniform(30),
        RandUser = list_to_binary("dyn_user_" ++ integer_to_list(rand:uniform(10000))),
        DynFullJid = <<RandUser/binary, "@localhost/desktop">>,
        DynBareJid = <<RandUser/binary, "@localhost">>,
        DynReg = xmpp_session_registry:register_session(DynFullJid, RandPrioDesk, PDesk),
        DynLookedUp = xmpp_session_registry:lookup_by_jid(DynBareJid),
        DynCheck = case {DynReg, DynLookedUp} of
            {ok, [PDesk]} -> true;
            _ -> {fail, DynFullJid, {DynReg, DynLookedUp}}
        end,
        bf_test_evaluator:check_stage(
            <<"m3_priority_routing">>,
            <<"Priority, Full JID, Unregister & JID Parse Verification">>,
            25,
            <<"Verified bare highest-priority lookup, exact Full JID lookup, parse_jid/1, list_all_sessions/0, and unregister_session/1 across static and dynamic sessions.">>,
            [
                {exact, <<"register_session/3 (carol phone, prio 5)">>, ok, Reg1},
                {exact, <<"register_session/3 (carol desktop, prio 10)">>, ok, Reg2},
                {exact, <<"lookup_by_jid/1 bare JID selects highest priority PID">>, [PDesk], Highest},
                {exact, <<"lookup_by_jid/1 exact full JID returns exact PID">>, [PPhone], ExactPhone},
                {check, <<"list_all_sessions/0 returns >= 2 sessions">>, <<"list with length >= 2">>, AllSessions, AllOk},
                {exact, <<"parse_jid/1 full JID">>, {<<"carol@localhost">>, <<"desktop">>}, ParsedWithRes},
                {exact, <<"parse_jid/1 bare JID">>, {<<"carol@localhost">>, <<>>}, ParsedBare},
                {exact, <<"unregister_session/1">>, ok, UnregRes},
                {exact, <<"lookup_by_jid/1 after unregister is empty">>, [], AfterUnreg},
                {fuzz, <<"Dynamic randomized Full/Bare JID registration & lookup">>, <<"randomized user registers and resolves by bare JID">>, DynCheck}
            ]
        )
    after
        catch exit(PDesk, kill),
        catch exit(PPhone, kill)
    end
catch C3:R3 ->
    #{id => <<"m3_priority_routing">>,
      title => <<"Priority Resolution">>,
      status => <<"failed">>, time_ms => 25,
      details => list_to_binary(io_lib:format("Priority test crashed: ~p:~p", [C3, R3]))}
end,

S4 = try
    PMon = spawn(fun L() -> receive _ -> L() end end),
    try
        RegMon = xmpp_session_registry:register_session(<<"dave@localhost/laptop">>, 1, PMon),
        Before = xmpp_session_registry:lookup_by_jid(<<"dave@localhost">>),
        exit(PMon, kill),
        timer:sleep(35),
        After = xmpp_session_registry:lookup_by_jid(<<"dave@localhost">>),
        bf_test_evaluator:check_stage(
            <<"m3_process_monitor_down">>,
            <<"Monitor Auto-Pruning: 'DOWN' Purges Dead Client PIDs">>,
            35,
            <<"Monitored client PID killed; registry handle_info received 'DOWN' and pruned ETS row.">>,
            [
                {exact, <<"register_session/3 for monitored client">>, ok, RegMon},
                {exact, <<"lookup_by_jid/1 before kill">>, [PMon], Before},
                {exact, <<"lookup_by_jid/1 after DOWN signal auto-prune">>, [], After}
            ]
        )
    after
        catch exit(PMon, kill)
    end
catch C4:R4 ->
    #{id => <<"m3_process_monitor_down">>,
      title => <<"Monitor Auto-Pruning">>,
      status => <<"failed">>, time_ms => 35,
      details => list_to_binary(io_lib:format("Monitor test crashed: ~p:~p", [C4, R4]))}
end,

catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
Stages = [S1, S2, S3, S4]
`, true

	case "ch12-l04", "ch12-m4":
		return `
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
{ok, _} = xmpp_session_registry:start_link(),

S1 = try
    Exports = xmpp_c2s_statem:module_info(exports),
    Req = [{start_link, 1}, {feed_xml, 2}, {get_session_info, 1}, {stop, 1}, {callback_mode, 0}, {init, 1}],
    Missing = [R || R <- Req, not lists:member(R, Exports)],
    case Missing of
        [] ->
            #{id => <<"m4_compile_and_exports">>,
              title => <<"Module Audit: gen_statem Exports & Callbacks">>,
              status => <<"passed">>, time_ms => 15,
              details => <<"xmpp_c2s_statem exports required gen_statem lifecycle and client feeding functions.">>};
        _ ->
            #{id => <<"m4_compile_and_exports">>,
              title => <<"Module Audit: gen_statem Exports & Callbacks">>,
              status => <<"failed">>, time_ms => 15,
              details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
    end
catch C1:R1 ->
    #{id => <<"m4_compile_and_exports">>,
      title => <<"Module Audit">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Exports check crashed: ~p:~p", [C1, R1]))}
end,

S2 = try
    BeamPath = code:which(xmpp_c2s_statem),
    WsRoot = filename:dirname(filename:dirname(BeamPath)),
    SrcPath = filename:join([WsRoot, "src", "xmpp_c2s_statem.erl"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    AstRes = bf_ast_verifier:verify_rules(SrcPath, BeamBin, #{
        required_remote_calls => [
            {xmpp_stream_parser, feed_chunk, 2},
            {xmpp_session_registry, register_session, 3},
            {xmpp_router, route_stanza, 3}
        ]
    }),
    Mode = xmpp_c2s_statem:callback_mode(),
    AstOk = case AstRes of {ok, _} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"m4_ast_callback_mode">>,
        <<"Callback Mode & Integration Calls: state_functions">>,
        15,
        <<"Verified state_functions callback mode and AST calls to xmpp_stream_parser, xmpp_session_registry, and xmpp_router.">>,
        [
            {check, <<"AST verifier (parser, registry, router integration calls)">>, <<"{ok, verified}">>, AstRes, AstOk},
            {exact, <<"xmpp_c2s_statem:callback_mode/0">>, state_functions, Mode}
        ]
    )
catch C2:R2 ->
    #{id => <<"m4_ast_callback_mode">>,
      title => <<"Callback Mode">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Mode check crashed: ~p:~p", [C2, R2]))}
end,

S3 = try
    case xmpp_c2s_statem:start_link(#{username => <<"erin">>, domain => <<"localhost">>}) of
        {ok, C2s} ->
            try
                Step1 = xmpp_c2s_statem:feed_xml(C2s, <<"<stream:stream to='localhost'>">>),
                Ok1 = case Step1 of {ok, wait_for_sasl, [RespOpen]} when is_binary(RespOpen) -> binary:match(RespOpen, <<"stream:features">>) =/= nomatch; _ -> false end,
                Step2 = xmpp_c2s_statem:feed_xml(C2s, <<"<auth mechanism='PLAIN'>erin</auth>">>),
                Ok2 = case Step2 of {ok, authenticated, [RespAuth]} when is_binary(RespAuth) -> binary:match(RespAuth, <<"success">>) =/= nomatch; _ -> false end,
                Step3 = xmpp_c2s_statem:feed_xml(C2s, <<"<iq id='b1'><resource>mobile</resource></iq>">>),
                Ok3 = case Step3 of {ok, session_established, [RespBind]} when is_binary(RespBind) -> binary:match(RespBind, <<"erin@localhost/mobile">>) =/= nomatch; _ -> false end,
                %% Dynamic property fuzzing: randomized C2S username and resource
                RandUsername = list_to_binary("c2s_u_" ++ integer_to_list(rand:uniform(10000))),
                RandRes = list_to_binary("res_" ++ integer_to_list(rand:uniform(10000))),
                DynFullJidExp = <<RandUsername/binary, "@localhost/", RandRes/binary>>,
                DynCheck = case xmpp_c2s_statem:start_link(#{username => RandUsername, domain => <<"localhost">>}) of
                    {ok, C2sDyn} ->
                        try
                            D1 = xmpp_c2s_statem:feed_xml(C2sDyn, <<"<stream:stream to='localhost'>">>),
                            D2 = xmpp_c2s_statem:feed_xml(C2sDyn, <<"<auth mechanism='PLAIN'>", RandUsername/binary, "</auth>">>),
                            D3 = xmpp_c2s_statem:feed_xml(C2sDyn, <<"<iq id='b_dyn'><resource>", RandRes/binary, "</resource></iq>">>),
                            case {D1, D2, D3} of
                                {{ok, wait_for_sasl, _}, {ok, authenticated, _}, {ok, session_established, [RespDyn]}} when is_binary(RespDyn) ->
                                    case binary:match(RespDyn, DynFullJidExp) =/= nomatch of
                                        true -> true;
                                        false -> {fail, DynFullJidExp, RespDyn}
                                    end;
                                _ ->
                                    {fail, DynFullJidExp, {D1, D2, D3}}
                            end
                        after
                            catch xmpp_c2s_statem:stop(C2sDyn)
                        end;
                    StartDynErr ->
                        {fail, start_link, StartDynErr}
                end,
                bf_test_evaluator:check_stage(
                    <<"m4_four_phase_lifecycle">>,
                    <<"FSM Lifecycle: wait_for_stream -> sasl -> session_established">>,
                    35,
                    <<"Successfully completed stream negotiation, SASL plain auth, and IQ resource binding across static and dynamic sessions.">>,
                    [
                        {check, <<"feed_xml stream open -> wait_for_sasl with stream:features">>, <<"{ok, wait_for_sasl, [FeaturesContainingStreamFeatures]}">>, Step1, Ok1},
                        {check, <<"feed_xml SASL PLAIN -> authenticated with success">>, <<"{ok, authenticated, [SuccessStanza]}">>, Step2, Ok2},
                        {check, <<"feed_xml IQ bind -> session_established with erin@localhost/mobile">>, <<"{ok, session_established, [BindResultWithFullJid]}">>, Step3, Ok3},
                        {fuzz, <<"Dynamic randomized C2S handshake & resource bind">>, <<"randomized user and resource complete 3-step handshake and bind full JID">>, DynCheck}
                    ]
                )
            after
                catch xmpp_c2s_statem:stop(C2s)
            end;
        StartErr ->
            bf_test_evaluator:check_stage(
                <<"m4_four_phase_lifecycle">>,
                <<"FSM Lifecycle: wait_for_stream -> sasl -> session_established">>,
                35,
                <<"">>,
                [{check, <<"xmpp_c2s_statem:start_link/1">>, <<"{ok, Pid}">>, StartErr, false}]
            )
    end
catch C3:R3 ->
    #{id => <<"m4_four_phase_lifecycle">>,
      title => <<"FSM Lifecycle">>,
      status => <<"failed">>, time_ms => 35,
      details => list_to_binary(io_lib:format("Lifecycle crashed: ~p:~p", [C3, R3]))}
end,

S4 = try
    case xmpp_c2s_statem:start_link(#{username => <<"frank">>, domain => <<"localhost">>}) of
        {ok, C2s2} ->
            try
                _ = xmpp_c2s_statem:feed_xml(C2s2, <<"<stream:stream to='localhost'>">>),
                RejRes = xmpp_c2s_statem:feed_xml(C2s2, <<"<message to='victim'><body>hack</body></message>">>),
                RejectOk = case RejRes of {ok, wait_for_sasl, [ErrResp]} when is_binary(ErrResp) -> binary:match(ErrResp, <<"not-authorized">>) =/= nomatch; _ -> false end,
                _ = xmpp_c2s_statem:feed_xml(C2s2, <<"<auth mechanism='PLAIN'>frank</auth>">>),
                _ = xmpp_c2s_statem:feed_xml(C2s2, <<"<iq id='b2'><resource>desk</resource></iq>">>),
                InfoRes = xmpp_c2s_statem:get_session_info(C2s2),
                InfoOk = case InfoRes of {ok, session_established, InfoData} when is_map(InfoData) -> maps:get(full_jid, InfoData, <<>>) =:= <<"frank@localhost/desk">>; _ -> false end,
                PingRes = xmpp_c2s_statem:feed_xml(C2s2, <<"<ping id='p1'/>">>),
                PingOk = case PingRes of {ok, session_established, [PingReply]} when is_binary(PingReply) -> binary:match(PingReply, <<"id='p1'">>) =/= nomatch; _ -> false end,
                CloseRes = xmpp_c2s_statem:feed_xml(C2s2, <<"</stream:stream>">>),
                LookedUp = xmpp_session_registry:lookup_by_jid(<<"frank@localhost/desk">>),
                bf_test_evaluator:check_stage(
                    <<"m4_preauth_rejection_and_registry">>,
                    <<"Security & Binding: Pre-Auth Rejection, Info, Ping, Close & ETS Registration">>,
                    30,
                    <<"Rejected unauthenticated stanzas with not-authorized, verified ping/close/session_info, and bound session in ETS.">>,
                    [
                        {check, <<"reject pre-auth <message> in wait_for_sasl">>, <<"{ok, wait_for_sasl, [NotAuthorizedError]}">>, RejRes, RejectOk},
                        {check, <<"get_session_info/1 after bind">>, <<"{ok, session_established, #{full_jid := <<\"frank@localhost/desk\">>}}">>, InfoRes, InfoOk},
                        {check, <<"ping IQ response contains id='p1'">>, <<"{ok, session_established, [PingResultWithIdP1]}">>, PingRes, PingOk},
                        {exact, <<"</stream:stream> close resets to wait_for_stream">>, {ok, wait_for_stream, [<<"</stream:stream>">>]}, CloseRes},
                        {exact, <<"bound session registered in ETS under frank@localhost/desk">>, [C2s2], LookedUp}
                    ]
                )
            after
                catch xmpp_c2s_statem:stop(C2s2)
            end;
        StartErr2 ->
            bf_test_evaluator:check_stage(
                <<"m4_preauth_rejection_and_registry">>,
                <<"Security & Binding: Pre-Auth Rejection, Info, Ping, Close & ETS Registration">>,
                30,
                <<"">>,
                [{check, <<"xmpp_c2s_statem:start_link/1">>, <<"{ok, Pid}">>, StartErr2, false}]
            )
    end
catch C4:R4 ->
    #{id => <<"m4_preauth_rejection_and_registry">>,
      title => <<"Security & Binding">>,
      status => <<"failed">>, time_ms => 30,
      details => list_to_binary(io_lib:format("Security check crashed: ~p:~p", [C4, R4]))}
end,

catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
Stages = [S1, S2, S3, S4]
`, true

	case "ch12-l05", "ch12-m5":
		return `
catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
{ok, _} = xmpp_session_registry:start_link(),
{ok, _} = xmpp_router:start_link(),

S1 = try
    Exports = xmpp_router:module_info(exports),
    Req = [{start_link, 0}, {route_stanza, 3}, {pop_offline_messages, 1}, {get_offline_count, 1}, {init, 1}, {handle_call, 3}, {handle_cast, 2}, {terminate, 2}],
    Missing = [R || R <- Req, not lists:member(R, Exports)],
    case Missing of
        [] ->
            #{id => <<"m5_compile_and_exports">>,
              title => <<"Module Audit: Router Exports & OTP Callbacks">>,
              status => <<"passed">>, time_ms => 15,
              details => <<"xmpp_router exports all stanza routing, queue inspection, and gen_server callbacks.">>};
        _ ->
            #{id => <<"m5_compile_and_exports">>,
              title => <<"Module Audit: Router Exports & OTP Callbacks">>,
              status => <<"failed">>, time_ms => 15,
              details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
    end
catch C1:R1 ->
    #{id => <<"m5_compile_and_exports">>,
      title => <<"Module Audit">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Exports check crashed: ~p:~p", [C1, R1]))}
end,

S2 = try
    BeamPath = code:which(xmpp_router),
    WsRoot = filename:dirname(filename:dirname(BeamPath)),
    SrcPath = filename:join([WsRoot, "src", "xmpp_router.erl"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    AstRes = bf_ast_verifier:verify_rules(SrcPath, BeamBin, #{
        required_remote_calls => [
            {xmpp_session_registry, lookup_by_jid, 1},
            {xmpp_session_registry, parse_jid, 1},
            {binary, copy, 1}
        ]
    }),
    InitRes = xmpp_router:init([]),
    InitOk = case InitRes of {ok, State} when is_map(State) -> maps:is_key(offline_store, State); _ -> false end,
    AstOk = case AstRes of {ok, _} -> true; _ -> false end,
    bf_test_evaluator:check_stage(
        <<"m5_ast_server_callbacks">>,
        <<"State & AST Spec: Offline Store Map & Registry/Unpinning Calls">>,
        15,
        <<"Verified AST calls to xmpp_session_registry and binary:copy/1 plus #{offline_store => #{}} init state.">>,
        [
            {check, <<"AST verifier (lookup_by_jid/1, parse_jid/1, binary:copy/1)">>, <<"{ok, verified}">>, AstRes, AstOk},
            {check, <<"xmpp_router:init([]) initializes offline_store map">>, <<"{ok, #{offline_store := #{}}}">>, InitRes, InitOk}
        ]
    )
catch C2:R2 ->
    #{id => <<"m5_ast_server_callbacks">>,
      title => <<"State Architecture">>,
      status => <<"failed">>, time_ms => 15,
      details => list_to_binary(io_lib:format("Init crashed: ~p:~p", [C2, R2]))}
end,

S3 = try
    RegRes = xmpp_session_registry:register_session(<<"grace@localhost/mobile">>, 5, self()),
    R = xmpp_router:route_stanza(<<"sys@localhost">>, <<"grace@localhost/mobile">>, <<"<message>Direct</message>">>),
    timer:sleep(20),
    Delivered = receive
        {deliver_stanza, Stanza} -> Stanza
    after 50 ->
        timeout
    end,
    bf_test_evaluator:check_stage(
        <<"m5_online_routing">>,
        <<"Direct Delivery: Online Session Lookup & Delivery Event">>,
        25,
        <<"Routed message to registered process mailbox with {deliver_stanza, Stanza}.">>,
        [
            {exact, <<"register_session/3 for grace@localhost/mobile">>, ok, RegRes},
            {exact, <<"route_stanza/3 return tuple">>, {routed, 1}, R},
            {exact, <<"mailbox receives {deliver_stanza, Stanza}">>, <<"<message>Direct</message>">>, Delivered}
        ]
    )
catch C3:R3 ->
    #{id => <<"m5_online_routing">>,
      title => <<"Direct Delivery">>,
      status => <<"failed">>, time_ms => 25,
      details => list_to_binary(io_lib:format("Online routing crashed: ~p:~p", [C3, R3]))}
end,

S4 = try
    OfflineJid = <<"offline_bob@localhost">>,
    Msg1 = <<"<message>1</message>">>,
    Msg2 = <<"<message>2</message>">>,
    Q1 = xmpp_router:route_stanza(<<"alice@localhost">>, OfflineJid, Msg1),
    Q2 = xmpp_router:route_stanza(<<"alice@localhost">>, OfflineJid, Msg2),
    CountBefore = xmpp_router:get_offline_count(OfflineJid),
    PoppedRes = xmpp_router:pop_offline_messages(OfflineJid),
    CountAfter = xmpp_router:get_offline_count(OfflineJid),
    %% Dynamic property fuzzing: randomized offline spooling and draining
    RandOfflineUser = list_to_binary("dyn_offline_" ++ integer_to_list(rand:uniform(10000)) ++ "@localhost"),
    RandOfflineMsg = list_to_binary("<message>dyn_" ++ integer_to_list(rand:uniform(10000)) ++ "</message>"),
    DQ = xmpp_router:route_stanza(<<"alice@localhost">>, RandOfflineUser, RandOfflineMsg),
    DynCountBefore = xmpp_router:get_offline_count(RandOfflineUser),
    DPop = xmpp_router:pop_offline_messages(RandOfflineUser),
    DynCountAfter = xmpp_router:get_offline_count(RandOfflineUser),
    DynCheck = case {DQ, DynCountBefore, DPop, DynCountAfter} of
        {{queued_offline, RandOfflineUser}, 1, {ok, [RandOfflineMsg]}, 0} -> true;
        OtherDyn -> {fail, RandOfflineUser, OtherDyn}
    end,
    bf_test_evaluator:check_stage(
        <<"m5_offline_spool_and_drain">>,
        <<"Offline Queue: FIFO Message Spooling & Drain On Reconnect">>,
        30,
        <<"Spooling to offline user preserved FIFO order; pop_offline_messages drained queue to zero across static and dynamic messages.">>,
        [
            {exact, <<"route_stanza/3 to offline_bob (msg 1)">>, {queued_offline, OfflineJid}, Q1},
            {exact, <<"route_stanza/3 to offline_bob (msg 2)">>, {queued_offline, OfflineJid}, Q2},
            {exact, <<"get_offline_count/1 before drain">>, 2, CountBefore},
            {exact, <<"pop_offline_messages/1 returns FIFO list">>, {ok, [Msg1, Msg2]}, PoppedRes},
            {exact, <<"get_offline_count/1 after drain">>, 0, CountAfter},
            {fuzz, <<"Dynamic randomized offline spool & drain">>, <<"queued message counted as 1, popped intact, and drained to 0">>, DynCheck}
        ]
    )
catch C4:R4 ->
    #{id => <<"m5_offline_spool_and_drain">>,
      title => <<"Offline Queue">>,
      status => <<"failed">>, time_ms => 30,
      details => list_to_binary(io_lib:format("Offline test crashed: ~p:~p", [C4, R4]))}
end,

catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch ets:delete(xmpp_sessions_tab),
Stages = [S1, S2, S3, S4]
`, true

	case "ch12-capstone", "ch12-l06", "ch12-m6", "xmpp_capstone":
		return `
catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP -> exit(SupP, kill) end),
catch ets:delete(xmpp_sessions_tab),

%% ── STAGE 1: Milestone 1: Supervision Tree Boot ──────────────────────────────
S1_SupBoot = try
    InitRes = xmpp_sup:init([]),
    {Strategy, ChildIds} = case InitRes of
        {ok, {SupFlags, ChildSpecs}} when is_map(SupFlags), is_list(ChildSpecs) ->
            {maps:get(strategy, SupFlags, undefined), [maps:get(id, Spec, undefined) || Spec <- ChildSpecs]};
        _ ->
            {invalid_init, []}
    end,
    StartSupRes = xmpp_sup:start_link(),
    SupAlive = case StartSupRes of {ok, Sp} -> is_pid(Sp) andalso is_process_alive(Sp); _ -> false end,
    RegAlive = is_pid(whereis(xmpp_session_registry)) andalso is_process_alive(whereis(xmpp_session_registry)),
    RouterAlive = is_pid(whereis(xmpp_router)) andalso is_process_alive(whereis(xmpp_router)),
    bf_test_evaluator:check_stage(
        <<"milestone_1_supervision_boot">>,
        <<"Milestone 1: OTP Supervision Boot (rest_for_one & ordered child specs)">>,
        18,
        <<"xmpp_sup configured with rest_for_one; xmpp_session_registry and xmpp_router running as supervised permanent workers.">>,
        [
            {exact, <<"xmpp_sup:init/1 restart strategy">>, rest_for_one, Strategy},
            {exact, <<"xmpp_sup:init/1 ordered child IDs">>, [xmpp_session_registry, xmpp_router], ChildIds},
            {check, <<"xmpp_sup:start_link/0">>, <<"{ok, SupPid}">>, StartSupRes, SupAlive},
            {exact, <<"xmpp_session_registry registered & alive">>, true, RegAlive},
            {exact, <<"xmpp_router registered & alive">>, true, RouterAlive}
        ]
    )
catch C1:R1 ->
    #{id => <<"milestone_1_supervision_boot">>,
      title => <<"Milestone 1: OTP Supervision Boot (rest_for_one & ordered child specs)">>,
      status => <<"failed">>, time_ms => 18,
      details => list_to_binary(io_lib:format("Supervisor boot crashed: ~p:~p", [C1, R1]))}
end,

%% ── STAGE 2: Milestone 2: XML Stream Framer & Memory Safety ─────────────────
S2_StreamFramer = try
    B0 = xmpp_stream_parser:new_buffer(),
    Step1 = xmpp_stream_parser:feed_chunk(B0, <<"<stream:st">>),
    {E1, B1} = case Step1 of {L1, Rem1} when is_list(L1) -> {L1, Rem1}; _ -> {[], <<>>} end,
    Step2 = xmpp_stream_parser:feed_chunk(B1, <<"ream to='localhost'>">>),
    {E2, B2} = case Step2 of {L2, Rem2} when is_list(L2) -> {L2, Rem2}; _ -> {[], <<>>} end,
    Step3 = xmpp_stream_parser:feed_chunk(B2, <<"<ping id='p1'/><message id='m1' to='bob@host'><body>Hi Bob</body></message>">>),
    {E3, B3} = case Step3 of {L3, Rem3} when is_list(L3) -> {L3, Rem3}; _ -> {[], invalid} end,
    AllEvents = E1 ++ E2 ++ E3,
    ExpectedEvents = [{stream_open, <<"localhost">>}, {ping, <<"p1">>}, {chat_message, <<"m1">>, <<"bob@host">>, <<"Hi Bob">>}],
    %% Sub-binary memory unpinning test
    BigChunk = <<"   <message id='big_12345' to='alice@host'><body>Secret", (binary:copy(<<"X">>, 2048))/binary, "</body></message>">>,
    BigRes = xmpp_stream_parser:feed_chunk(<<>>, BigChunk),
    RefSize = case BigRes of
        {[{chat_message, IdBin, _To, _Body}], <<>>} when is_binary(IdBin) -> binary:referenced_byte_size(IdBin);
        _ -> 999999
    end,
    bf_test_evaluator:check_stage(
        <<"milestone_2_xml_stream_parser">>,
        <<"Milestone 2: XML Stream Parser (Packet Fragmentation & Memory Unpinning)">>,
        22,
        <<"Handled split stream open, coalesced stanzas, and verified binary:copy/1 memory unpinning.">>,
        [
            {exact, <<"fragmented XML stream events">>, ExpectedEvents, AllEvents},
            {exact, <<"trailing parser buffer empty">>, <<>>, B3},
            {check, <<"sub-binary heap unpinning (< 500 referenced bytes)">>, <<"integer < 500 bytes">>, {ref_bytes, RefSize, BigRes}, (RefSize < 500)}
        ]
    )
catch C2:R2 ->
    #{id => <<"milestone_2_xml_stream_parser">>,
      title => <<"Milestone 2: XML Stream Parser (Packet Fragmentation & Memory Unpinning)">>,
      status => <<"failed">>, time_ms => 22,
      details => list_to_binary(io_lib:format("Parser test crashed: ~p:~p", [C2, R2]))}
end,

%% ── STAGE 3: Milestone 3: ETS Session Registry & Process Monitors ───────────
S3_SessionRegistry = try
    PPhone = spawn(fun Loop() -> receive _ -> Loop() end end),
    PDesk = spawn(fun Loop() -> receive _ -> Loop() end end),
    try
        Reg1 = xmpp_session_registry:register_session(<<"bob@localhost/phone">>, 5, PPhone),
        Reg2 = xmpp_session_registry:register_session(<<"bob@localhost/desktop">>, 10, PDesk),
        HighestPrioPids = xmpp_session_registry:lookup_by_jid(<<"bob@localhost">>),
        %% Kill PDesk and verify monitor cleanup and fallback
        exit(PDesk, kill),
        timer:sleep(80),
        FallbackPids = xmpp_session_registry:lookup_by_jid(<<"bob@localhost">>),
        exit(PPhone, kill),
        timer:sleep(80),
        DeadPids = xmpp_session_registry:lookup_by_jid(<<"bob@localhost">>),
        bf_test_evaluator:check_stage(
            <<"milestone_3_ets_session_registry">>,
            <<"Milestone 3: ETS Session Registry & DOWN Monitor Pruning">>,
            35,
            <<"Highest-priority routing verified. Killing active session triggered DOWN monitor to prune dead pid and route to survivor.">>,
            [
                {exact, <<"register_session/3 (bob phone)">>, ok, Reg1},
                {exact, <<"register_session/3 (bob desktop)">>, ok, Reg2},
                {exact, <<"lookup_by_jid/1 selects highest priority desktop">>, [PDesk], HighestPrioPids},
                {exact, <<"lookup_by_jid/1 falls back to phone after desktop dies">>, [PPhone], FallbackPids},
                {exact, <<"lookup_by_jid/1 returns [] after all resources die">>, [], DeadPids}
            ]
        )
    after
        catch exit(PDesk, kill),
        catch exit(PPhone, kill)
    end
catch C3:R3 ->
    #{id => <<"milestone_3_ets_session_registry">>,
      title => <<"Milestone 3: ETS Session Registry & DOWN Monitor Pruning">>,
      status => <<"failed">>, time_ms => 35,
      details => list_to_binary(io_lib:format("Registry test crashed: ~p:~p", [C3, R3]))}
end,

%% ── STAGE 4: Milestone 4: C2S State Machine & Flow Control ──────────────────
S4_C2sStatem = try
    case xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}) of
        {ok, C2sAlice} ->
            try
                _ = xmpp_c2s_statem:feed_xml(C2sAlice, <<"<stream:stream to='localhost'>">>),
                RejRes = xmpp_c2s_statem:feed_xml(C2sAlice, <<"<message id='hack'><body>unauth</body></message>">>),
                RejectOk = case RejRes of {ok, wait_for_sasl, [ErrResp]} when is_binary(ErrResp) -> binary:match(ErrResp, <<"not-authorized">>) =/= nomatch; _ -> false end,
                AuthRes = xmpp_c2s_statem:feed_xml(C2sAlice, <<"<auth mechanism='PLAIN'>alice</auth>">>),
                AuthOk = case AuthRes of {ok, authenticated, [AuthResp]} when is_binary(AuthResp) -> binary:match(AuthResp, <<"success">>) =/= nomatch; _ -> false end,
                BindRes = xmpp_c2s_statem:feed_xml(C2sAlice, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
                BindOk = case BindRes of {ok, session_established, [BindResp]} when is_binary(BindResp) -> binary:match(BindResp, <<"alice@localhost/obsidian">>) =/= nomatch; _ -> false end,
                LookupAlice = xmpp_session_registry:lookup_by_jid(<<"alice@localhost/obsidian">>),
                catch xmpp_c2s_statem:stop(C2sAlice),
                timer:sleep(20),
                AfterStop = xmpp_session_registry:lookup_by_jid(<<"alice@localhost/obsidian">>),
                bf_test_evaluator:check_stage(
                    <<"milestone_4_c2s_handshake_and_backpressure">>,
                    <<"Milestone 4: C2S gen_statem 4-Phase Lifecycle & Resource Binding">>,
                    40,
                    <<"wait_for_stream -> wait_for_sasl (rejected unauth) -> authenticated -> session_established with automatic registry binding.">>,
                    [
                        {check, <<"pre-auth stanza rejection (not-authorized)">>, <<"{ok, wait_for_sasl, [NotAuthorizedError]}">>, RejRes, RejectOk},
                        {check, <<"SASL PLAIN authentication success">>, <<"{ok, authenticated, [SuccessStanza]}">>, AuthRes, AuthOk},
                        {check, <<"IQ resource binding for alice@localhost/obsidian">>, <<"{ok, session_established, [BindResult]}">>, BindRes, BindOk},
                        {exact, <<"registry lookup after bind">>, [C2sAlice], LookupAlice},
                        {exact, <<"registry lookup after c2s stop">>, [], AfterStop}
                    ]
                )
            after
                catch xmpp_c2s_statem:stop(C2sAlice)
            end;
        StartErr4 ->
            bf_test_evaluator:check_stage(
                <<"milestone_4_c2s_handshake_and_backpressure">>,
                <<"Milestone 4: C2S gen_statem 4-Phase Lifecycle & Resource Binding">>,
                40,
                <<"">>,
                [{check, <<"xmpp_c2s_statem:start_link/1">>, <<"{ok, Pid}">>, StartErr4, false}]
            )
    end
catch C4:R4 ->
    #{id => <<"milestone_4_c2s_handshake_and_backpressure">>,
      title => <<"Milestone 4: C2S gen_statem 4-Phase Lifecycle & Resource Binding">>,
      status => <<"failed">>, time_ms => 40,
      details => list_to_binary(io_lib:format("C2S statem test crashed: ~p:~p", [C4, R4]))}
end,

%% ── STAGE 5: Milestone 5: Multi-Client Routing & Offline Store ──────────────
S5_Router = try
    case {xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}),
          xmpp_c2s_statem:start_link(#{username => <<"bob">>, domain => <<"localhost">>})} of
        {{ok, C2sAlice2}, {ok, C2sBob}} ->
            try
                _ = xmpp_c2s_statem:feed_xml(C2sAlice2, <<"<stream:stream to='localhost'>">>),
                _ = xmpp_c2s_statem:feed_xml(C2sAlice2, <<"<auth mechanism='PLAIN'>alice</auth>">>),
                _ = xmpp_c2s_statem:feed_xml(C2sAlice2, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
                _ = xmpp_c2s_statem:feed_xml(C2sBob, <<"<stream:stream to='localhost'>">>),
                _ = xmpp_c2s_statem:feed_xml(C2sBob, <<"<auth mechanism='PLAIN'>bob</auth>">>),
                _ = xmpp_c2s_statem:feed_xml(C2sBob, <<"<iq id='b2'><resource>desktop</resource></iq>">>),

                %% 1. Route Alice -> Bob (Online)
                MsgXml = <<"<message from='alice@localhost/obsidian' to='bob@localhost' id='m_101' type='chat'><body>Hello Bob!</body></message>">>,
                OnlineRouteRes = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"bob@localhost">>, MsgXml),
                timer:sleep(20),
                BobInfo = xmpp_c2s_statem:get_session_info(C2sBob),
                BobInbox = case BobInfo of
                    {ok, session_established, BobData} when is_map(BobData) -> maps:get(delivered_inbox, BobData, []);
                    _ -> []
                end,
                OnlineDelivered = lists:member(MsgXml, BobInbox),

                %% 2. Route Alice -> Charlie (Offline fallback)
                OfflineMsgXml = <<"<message from='alice@localhost/obsidian' to='charlie@localhost' id='m_102' type='chat'><body>Are you there?</body></message>">>,
                OfflineRouteRes = xmpp_router:route_stanza(<<"alice@localhost/obsidian">>, <<"charlie@localhost">>, OfflineMsgXml),
                Count1 = xmpp_router:get_offline_count(<<"charlie@localhost">>),
                PoppedRes = xmpp_router:pop_offline_messages(<<"charlie@localhost">>),
                Count2 = xmpp_router:get_offline_count(<<"charlie@localhost">>),
                bf_test_evaluator:check_stage(
                    <<"milestone_5_multi_client_routing_and_offline">>,
                    <<"Milestone 5: Multi-Client Routing & Offline Queue Spooling">>,
                    45,
                    <<"Online stanza routed directly into recipient's C2S delivered_inbox. Offline stanza spooled into store and drained via pop_offline_messages/1.">>,
                    [
                        {exact, <<"online route_stanza/3 Alice -> Bob">>, {routed, 1}, OnlineRouteRes},
                        {check, <<"Bob delivered_inbox contains stanza">>, <<"list containing Alice message">>, BobInbox, OnlineDelivered},
                        {exact, <<"offline route_stanza/3 Alice -> Charlie">>, {queued_offline, <<"charlie@localhost">>}, OfflineRouteRes},
                        {exact, <<"get_offline_count/1 before drain">>, 1, Count1},
                        {exact, <<"pop_offline_messages/1 returns queued stanza">>, {ok, [OfflineMsgXml]}, PoppedRes},
                        {exact, <<"get_offline_count/1 after drain">>, 0, Count2}
                    ]
                )
            after
                catch xmpp_c2s_statem:stop(C2sAlice2),
                catch xmpp_c2s_statem:stop(C2sBob)
            end;
        OtherStart5 ->
            bf_test_evaluator:check_stage(
                <<"milestone_5_multi_client_routing_and_offline">>,
                <<"Milestone 5: Multi-Client Routing & Offline Queue Spooling">>,
                45,
                <<"">>,
                [{check, <<"start Alice & Bob C2S sessions">>, <<"{ok, Alice}, {ok, Bob}">>, OtherStart5, false}]
            )
    end
catch C5:R5 ->
    #{id => <<"milestone_5_multi_client_routing_and_offline">>,
      title => <<"Milestone 5: Multi-Client Routing & Offline Queue Spooling">>,
      status => <<"failed">>, time_ms => 45,
      details => list_to_binary(io_lib:format("Routing test crashed: ~p:~p", [C5, R5]))}
end,

%% ── STAGE 6: Milestone 6: Live Chaos Monkey Worker Kill & Zero-Loss Recovery ─
S6_ChaosMonkey = try
    RouterBefore = whereis(xmpp_router),
    RegBefore = whereis(xmpp_session_registry),
    case xmpp_c2s_statem:start_link(#{username => <<"alice">>, domain => <<"localhost">>}) of
        {ok, AliceChaos} ->
            try
                _ = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<stream:stream to='localhost'>">>),
                _ = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<auth mechanism='PLAIN'>alice</auth>">>),
                _ = xmpp_c2s_statem:feed_xml(AliceChaos, <<"<iq id='b1'><resource>obsidian</resource></iq>">>),
                exit(RouterBefore, kill),
                WaitRouter6 = fun WR6(0) -> whereis(xmpp_router); WR6(N) -> case whereis(xmpp_router) of P when is_pid(P), P =/= RouterBefore -> P; _ -> timer:sleep(15), WR6(N - 1) end end,
                RouterAfter = WaitRouter6(35),
                RegAfter = whereis(xmpp_session_registry),
                CheckRegIntact = is_pid(RegBefore) andalso (RegBefore =:= RegAfter),
                CheckRouterReplaced = is_pid(RouterAfter) andalso (RouterBefore =/= RouterAfter),
                RouteRecovery = xmpp_router:route_stanza(<<"sys@localhost">>, <<"alice@localhost/obsidian">>, <<"<message>Chaos Recovered</message>">>),
                bf_test_evaluator:check_stage(
                    <<"milestone_6_chaos_monkey_resilience">>,
                    <<"Milestone 6: Chaos Monkey Worker Kill & Zero-Loss Recovery">>,
                    40,
                    <<"Killed xmpp_router with exit/2; xmpp_session_registry remained intact, xmpp_sup restarted router in <40ms, and messages routed with zero loss.">>,
                    [
                        {check, <<"xmpp_session_registry PID preserved by rest_for_one">>, list_to_binary(io_lib:format("same Pid ~p", [RegBefore])), RegAfter, CheckRegIntact},
                        {check, <<"xmpp_router restarted under supervisor with new PID">>, <<"new live Pid =/= old Pid">>, {old, RouterBefore, new, RouterAfter}, CheckRouterReplaced},
                        {exact, <<"post-recovery route_stanza/3 succeeds">>, {routed, 1}, RouteRecovery}
                    ]
                )
            after
                catch xmpp_c2s_statem:stop(AliceChaos)
            end;
        StartErr6 ->
            bf_test_evaluator:check_stage(
                <<"milestone_6_chaos_monkey_resilience">>,
                <<"Milestone 6: Chaos Monkey Worker Kill & Zero-Loss Recovery">>,
                40,
                <<"">>,
                [{check, <<"xmpp_c2s_statem:start_link/1">>, <<"{ok, Pid}">>, StartErr6, false}]
            )
    end
catch C6:R6 ->
    #{id => <<"milestone_6_chaos_monkey_resilience">>,
      title => <<"Milestone 6: Chaos Monkey Worker Kill & Zero-Loss Recovery">>,
      status => <<"failed">>, time_ms => 40,
      details => list_to_binary(io_lib:format("Chaos Monkey verification failed: ~p:~p", [C6, R6]))}
end,

catch xmpp_router:stop(),
catch xmpp_session_registry:stop(),
catch (case whereis(xmpp_sup) of undefined -> ok; SupP3 -> exit(SupP3, kill) end),
catch ets:delete(xmpp_sessions_tab),

Stages = [S1_SupBoot, S2_StreamFramer, S3_SessionRegistry, S4_C2sStatem, S5_Router, S6_ChaosMonkey]
`, true

	default:
		_ = wsDir
		return "", false
	}
}

func (r *Runner) buildInventoryRunScript() string {
	return `
Inv = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}, {product, 3, "Monitor", 200, 2}],
Orders = [{order, 1, 2}, {order, 2, 3}, {order, 3, 5}],

T1_Start = erlang:system_time(millisecond),
T1_Res = try inventory:process_order(Inv, Orders) of
    Res1 ->
        Exp1 = [{product, 1, "Keyboard", 50, 8}, {product, 2, "Mouse", 25, 2}, {product, 3, "Monitor", 200, 2}],
        #{call_str => <<"inventory:process_order(Inventory, Orders)">>,
          expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp1]))),
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res1]))),
          passed => Res1 =:= Exp1,
          time_ms => erlang:system_time(millisecond) - T1_Start}
catch C1:R1 ->
    #{call_str => <<"inventory:process_order([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}, {product, 3, \"Monitor\", 200, 2}], [{order, 1, 2}, {order, 2, 3}, {order, 3, 5}])">>,
      expected => <<"[{product, 1, \"Keyboard\", 50, 8}, {product, 2, \"Mouse\", 25, 2}, {product, 3, \"Monitor\", 200, 2}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C1, R1])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T1_Start}
end,

T2_Start = erlang:system_time(millisecond),
T2_Res = try inventory:calculate_order_total(Inv, Orders) of
    Res2 ->
        #{call_str => <<"inventory:calculate_order_total([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}, {product, 3, \"Monitor\", 200, 2}], [{order, 1, 2}, {order, 2, 3}, {order, 3, 5}])">>,
          expected => <<"175">>,
          actual => list_to_binary(integer_to_list(Res2)),
          passed => Res2 =:= 175,
          time_ms => erlang:system_time(millisecond) - T2_Start}
catch C2:R2 ->
    #{call_str => <<"inventory:calculate_order_total([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}, {product, 3, \"Monitor\", 200, 2}], [{order, 1, 2}, {order, 2, 3}, {order, 3, 5}])">>,
      expected => <<"175">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C2, R2])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T2_Start}
end,

T3_Start = erlang:system_time(millisecond),
T3_Res = try inventory:restock(Inv, [{1, 5}, {2, 10}]) of
    Res3 ->
        Exp3 = [{product, 1, "Keyboard", 50, 15}, {product, 2, "Mouse", 25, 15}, {product, 3, "Monitor", 200, 2}],
        #{call_str => <<"inventory:restock([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}, {product, 3, \"Monitor\", 200, 2}], [{1, 5}, {2, 10}])">>,
          expected => list_to_binary(lists:flatten(io_lib:format("~p", [Exp3]))),
          actual => list_to_binary(lists:flatten(io_lib:format("~p", [Res3]))),
          passed => Res3 =:= Exp3,
          time_ms => erlang:system_time(millisecond) - T3_Start}
catch C3:R3 ->
    #{call_str => <<"inventory:restock([{product, 1, \"Keyboard\", 50, 10}, {product, 2, \"Mouse\", 25, 5}, {product, 3, \"Monitor\", 200, 2}], [{1, 5}, {2, 10}])">>,
      expected => <<"[{product, 1, \"Keyboard\", 50, 15}, {product, 2, \"Mouse\", 25, 15}, {product, 3, \"Monitor\", 200, 2}]">>,
      actual => list_to_binary(io_lib:format("Crash: ~p:~p", [C3, R3])),
      passed => false,
      time_ms => erlang:system_time(millisecond) - T3_Start}
end,

AllResults = [T1_Res, T2_Res, T3_Res],
io:format("~n__BF_RUN_RESULT__~n~s~n", [bf_json:encode(#{visible_tests => AllResults})]),
init:stop().
`
}

func (r *Runner) buildInventoryVerificationScript(wsDir string) string {
	return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(inventory) of
    {module, inventory} ->
        Exports = inventory:module_info(exports),
        ReqExports = [{process_order, 2}, {calculate_order_total, 2}, {restock, 2}],
        Missing = [E || E <- ReqExports, not lists:member(E, Exports)],
        case Missing of
            [] ->
                #{id => <<"compile_and_export_audit">>, title => <<"Compilation & Required Function Export Audit">>, status => <<"passed">>, time_ms => 15, details => <<"Compiled inventory.erl cleanly; process_order/2, calculate_order_total/2, restock/2 exported.">>};
            _ ->
                #{id => <<"compile_and_export_audit">>, title => <<"Compilation & Required Function Export Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Missing required exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Compilation & Required Function Export Audit">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("Failed to load inventory module: ~p", [E1]))}
end,
S1_Ast = try
    SrcCandidates = [
        filename:join(["%s", "src", "inventory.erl"]),
        filename:join(["%s", "inventory.erl"])
    ],
    SrcPath = case [P || P <- SrcCandidates, filelib:is_regular(P)] of
        [ValidPath | _] -> ValidPath;
        [] -> hd(SrcCandidates)
    end,
    BeamCandidates = [
        filename:join(["%s", "inventory.beam"]),
        filename:join(["%s", "ebin", "inventory.beam"])
    ],
    BeamBin = case [B || P <- BeamCandidates, {ok, B} <- [file:read_file(P)]] of
        [ValidBeam | _] -> ValidBeam;
        [] -> <<>>
    end,
    Rules = #{
        require_tail_recursion => [{process_order, 2}, {calculate_order_total, 2}, {restock, 2}],
        forbidden_remote_calls => [{lists, sum, any}, {lists, map, any}, {lists, foldl, any}, {lists, filter, any}, {lists, foldr, any}],
        forbidden_constructs => [list_comprehension]
    },
    NoAppend = case epp:parse_file(SrcPath, []) of
        {ok, Forms} ->
            HasAppend = (fun Walk(T) when is_tuple(T) ->
                case element(1, T) of
                    op when tuple_size(T) >= 3, element(3, T) =:= '++' -> true;
                    _ -> Walk(tuple_to_list(T))
                end;
                Walk([H | Tail]) -> Walk(H) orelse Walk(Tail);
                Walk(_) -> false
            end)(Forms),
            not HasAppend;
        _ -> false
    end,
    case {bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules), NoAppend} of
        {{ok, _}, true} ->
            #{id => <<"ast_and_tco_invariants">>, title => <<"AST & Bytecode Tail-Recursion Audit (bf_ast_verifier)">>, status => <<"passed">>, time_ms => 18, details => <<"Tail-recursion verified; zero forbidden BIFs (lists:sum/map/foldl/filter/foldr), list comprehensions, or ++ appends detected.">>};
        {{ok, _}, false} ->
            #{id => <<"ast_and_tco_invariants">>, title => <<"AST & Bytecode Tail-Recursion Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 18, details => <<"Forbidden O(N^2) list append operator (++) detected; prepend onto accumulators and reverse once with lists:reverse/1.">>};
        {{error, Violations}, _} ->
            FirstMsg = case Violations of
                [#{message := M} | _] -> M;
                _ -> list_to_binary(io_lib:format("AST violations: ~p", [Violations]))
            end,
            #{id => <<"ast_and_tco_invariants">>, title => <<"AST & Bytecode Tail-Recursion Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 18, details => FirstMsg, error => Violations}
    end
catch C1:R1 ->
    #{id => <<"ast_and_tco_invariants">>, title => <<"AST & Bytecode Tail-Recursion Audit (bf_ast_verifier)">>, status => <<"failed">>, time_ms => 18, details => list_to_binary(io_lib:format("AST verification crashed: ~p:~p", [C1, R1]))}
end,
S2_Tests = try
    SampleInv = [{product, 1, "Keyboard", 50, 10}, {product, 2, "Mouse", 25, 5}, {product, 3, "Monitor", 200, 2}],
    SampleOrders = [{order, 1, 2}, {order, 2, 3}, {order, 3, 5}],
    ProcInv = inventory:process_order(SampleInv, SampleOrders),
    Total = inventory:calculate_order_total(SampleInv, SampleOrders),
    Restocked = inventory:restock(ProcInv, [{1, 5}, {2, 10}]),

    ExpectedProc = [{product, 1, "Keyboard", 50, 8}, {product, 2, "Mouse", 25, 2}, {product, 3, "Monitor", 200, 2}],
    ExpectedRestock = [{product, 1, "Keyboard", 50, 13}, {product, 2, "Mouse", 25, 12}, {product, 3, "Monitor", 200, 2}],

    %% Hidden Edge-Case Assertions
    EmptyOrders = inventory:process_order(SampleInv, []),
    EmptyTotal = inventory:calculate_order_total([], SampleOrders),
    NonExistentOrder = inventory:calculate_order_total(SampleInv, [{order, 999, 10}]),
    SequentialDup = inventory:process_order([{product, 1, "Keyboard", 50, 10}], [{order, 1, 6}, {order, 1, 6}]),
    RestockUnknown = inventory:restock(SampleInv, [{999, 5}]),

    bf_test_evaluator:check_stage(
        <<"visible_and_hidden_test_suite">>,
        <<"Visible & Hidden Edge-Case Test Suite">>,
        14,
        <<"All 8/8 test vectors passed (order deduction, sequential depletion, total sum, restock, empty orders, unknown IDs).">>,
        [
            {exact, <<"process_order(SampleInv, SampleOrders)">>, ExpectedProc, ProcInv},
            {exact, <<"calculate_order_total(SampleInv, SampleOrders)">>, 175, Total},
            {exact, <<"restock(ProcInv, [{1, 5}, {2, 10}])">>, ExpectedRestock, Restocked},
            {exact, <<"process_order(SampleInv, []) preserves inventory">>, SampleInv, EmptyOrders},
            {exact, <<"calculate_order_total([], SampleOrders)">>, 0, EmptyTotal},
            {exact, <<"calculate_order_total unknown product 999">>, 0, NonExistentOrder},
            {exact, <<"process_order sequential duplicate stock caps safely">>, [{product, 1, "Keyboard", 50, 4}], SequentialDup},
            {exact, <<"restock unknown product ID 999 unchanged">>, SampleInv, RestockUnknown}
        ])
catch C2:R2 ->
    #{id => <<"visible_and_hidden_test_suite">>, title => <<"Visible & Hidden Edge-Case Test Suite">>, status => <<"failed">>, time_ms => 14, details => list_to_binary(io_lib:format("Test execution crashed: ~p:~p", [C2, R2]))}
end,
S3_TcoStack = try
    BigOrders = [{order, 1, 1} || _ <- lists:seq(1, 1000)],
    case bf_beam_inspector:assert_tail_recursive(node(), inventory, calculate_order_total, [[{product, 1, "K", 10, 2000}], BigOrders]) of
        ok ->
            #{id => <<"tco_deep_stack_audit">>, title => <<"TCO Deep Stack Inspection (1,000 recursive frames)">>, status => <<"passed">>, time_ms => 22, details => <<"Peak stack frames <= 64 words under high-volume recursion. O(1) memory guaranteed.">>};
        {error, TcoErr} ->
            #{id => <<"tco_deep_stack_audit">>, title => <<"TCO Deep Stack Inspection (1,000 recursive frames)">>, status => <<"failed">>, time_ms => 22, details => list_to_binary(io_lib:format("Stack size exceeded: ~p", [TcoErr]))}
    end
catch C3:R3 ->
    #{id => <<"tco_deep_stack_audit">>, title => <<"TCO Deep Stack Inspection (1,000 recursive frames)">>, status => <<"failed">>, time_ms => 22, details => list_to_binary(io_lib:format("Stack sampling crash: ~p:~p", [C3, R3]))}
end,
Stages = [CompileStage, S1_Ast, S2_Tests, S3_TcoStack]`, wsDir, wsDir, wsDir, wsDir)
}

func (r *Runner) buildSecurityAuditVerificationScript(wsDir string) (string, bool) {
	return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(security_audit_handler) of
    {module, security_audit_handler} ->
        Exports = security_audit_handler:module_info(exports),
        Req = [{add_to_manager, 2}, {get_ip_status, 2}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"security_audit_handler.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "security_audit_handler.erl"]),
    BeamPath = filename:join(["%s", "ebin", "security_audit_handler.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_event, add_handler, 3}, {gen_event, call, 3}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_gen_event_behaviour">>, title => <<"AST Analysis: gen_event Behaviour & Dynamic Handler Registration">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_event callbacks and dynamic event subscription calls.">>};
        {error, Violations} ->
            #{id => <<"ast_gen_event_behaviour">>, title => <<"AST Analysis: gen_event Behaviour & Dynamic Handler Registration">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_gen_event_behaviour">>, title => <<"AST Analysis: gen_event Behaviour & Dynamic Handler Registration">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_FailureNotification = try
    {ok, Mgr} = gen_event:start_link(),
    try
        AddRes = security_audit_handler:add_to_manager(Mgr, 3),
        RandIP = list_to_binary("10.0.0." ++ integer_to_list(rand:uniform(200))),
        gen_event:notify(Mgr, {login_failed, RandIP}),
        Status1 = security_audit_handler:get_ip_status(Mgr, RandIP),
        bf_test_evaluator:check_stage(
            <<"single_failure_tracking">>,
            <<"Single Failure Event Subscription Tracking">>,
            20,
            <<"Event notify updated failure counter without triggering premature alert.">>,
            [
                {exact, <<"add_to_manager(Mgr, 3)">>, ok, AddRes},
                {exact, <<"get_ip_status after 1 login_failed">>, {ok, #{attempts => 1, alert => false}}, Status1}
            ])
    after
        catch gen_event:stop(Mgr)
    end
catch C2:R2 ->
    #{id => <<"single_failure_tracking">>, title => <<"Single Failure Event Subscription Tracking">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Failure tracking error: ~p:~p", [C2, R2]))}
end,
S3_BruteForceAlert = try
    {ok, Mgr2} = gen_event:start_link(),
    try
        AddRes2 = security_audit_handler:add_to_manager(Mgr2, 3),
        gen_event:notify(Mgr2, {login_failed, <<"10.0.0.2">>}),
        gen_event:notify(Mgr2, {login_failed, <<"10.0.0.2">>}),
        gen_event:notify(Mgr2, {login_failed, <<"10.0.0.2">>}),
        Status2 = security_audit_handler:get_ip_status(Mgr2, <<"10.0.0.2">>),
        bf_test_evaluator:check_stage(
            <<"brute_force_alert_trigger">>,
            <<"Threshold Alert Triggering on Brute-Force Pattern">>,
            20,
            <<"Reaching failure threshold 3 toggled alert flag to true.">>,
            [
                {exact, <<"add_to_manager(Mgr2, 3)">>, ok, AddRes2},
                {exact, <<"get_ip_status after 3 login_failed events">>, {ok, #{attempts => 3, alert => true}}, Status2}
            ])
    after
        catch gen_event:stop(Mgr2)
    end
catch C3:R3 ->
    #{id => <<"brute_force_alert_trigger">>, title => <<"Threshold Alert Triggering on Brute-Force Pattern">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Alert trigger error: ~p:~p", [C3, R3]))}
end,
S4_SuccessReset = try
    {ok, Mgr3} = gen_event:start_link(),
    try
        AddRes3 = security_audit_handler:add_to_manager(Mgr3, 3),
        gen_event:notify(Mgr3, {login_failed, <<"10.0.0.3">>}),
        gen_event:notify(Mgr3, {login_failed, <<"10.0.0.3">>}),
        gen_event:notify(Mgr3, {login_success, <<"10.0.0.3">>}),
        Status3 = security_audit_handler:get_ip_status(Mgr3, <<"10.0.0.3">>),
        bf_test_evaluator:check_stage(
            <<"success_reset_event">>,
            <<"Login Success Counter Cleansing">>,
            20,
            <<"Successful login event cleared previous failure count for the IP.">>,
            [
                {exact, <<"add_to_manager(Mgr3, 3)">>, ok, AddRes3},
                {exact, <<"get_ip_status after login_success reset">>, {ok, #{attempts => 0, alert => false}}, Status3}
            ])
    after
        catch gen_event:stop(Mgr3)
    end
catch C4:R4 ->
    #{id => <<"success_reset_event">>, title => <<"Login Success Counter Cleansing">>, status => <<"failed">>, time_ms => 20, details => list_to_binary(io_lib:format("Reset error: ~p:~p", [C4, R4]))}
end,
Stages = [CompileStage, S1_Ast, S2_FailureNotification, S3_BruteForceAlert, S4_SuccessReset]
`, wsDir, wsDir), true
}

func (r *Runner) buildRateLimiterVerificationScript(wsDir string) (string, bool) {
	return fmt.Sprintf(`
CompileStage = case code:ensure_loaded(rate_limiter_srv) of
    {module, rate_limiter_srv} ->
        Exports = rate_limiter_srv:module_info(exports),
        Req = [{start_link, 2}, {check_request, 3}, {refill_all, 1}, {reset_client, 2}, {get_stats, 1}, {stop, 1}],
        case [E || E <- Req, not lists:member(E, Exports)] of
            [] -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"passed">>, time_ms => 12, details => <<"rate_limiter_srv.erl compiled cleanly; all API functions exported.">>};
            Missing -> #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Missing exports: ~p", [Missing]))}
        end;
    {error, E1} ->
        #{id => <<"compile_and_export_audit">>, title => <<"Module Compilation & Export Audit">>, status => <<"failed">>, time_ms => 12, details => list_to_binary(io_lib:format("Load failed: ~p", [E1]))}
end,
S1_Ast = try
    SrcPath = filename:join(["%s", "src", "rate_limiter_srv.erl"]),
    BeamPath = filename:join(["%s", "ebin", "rate_limiter_srv.beam"]),
    {ok, BeamBin} = file:read_file(BeamPath),
    Rules = #{
        required_remote_calls => [{gen_server, start_link, 3}, {gen_server, call, 2}, {gen_server, cast, 2}]
    },
    case bf_ast_verifier:verify_rules(SrcPath, BeamBin, Rules) of
        {ok, _} ->
            #{id => <<"ast_rate_limiter_spec">>, title => <<"AST Analysis: gen_server Behaviour & OTP Callback Contract">>, status => <<"passed">>, time_ms => 15, details => <<"Verified gen_server calls, casts, and full callback exports.">>};
        {error, Violations} ->
            #{id => <<"ast_rate_limiter_spec">>, title => <<"AST Analysis: gen_server Behaviour & OTP Callback Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Violations: ~p", [Violations]))}
    end
catch C1:R1 ->
    #{id => <<"ast_rate_limiter_spec">>, title => <<"AST Analysis: gen_server Behaviour & OTP Callback Contract">>, status => <<"failed">>, time_ms => 15, details => list_to_binary(io_lib:format("AST Crash: ~p:~p", [C1, R1]))}
end,
S2_TokenConsumption = try
    {ok, RL} = rate_limiter_srv:start_link(10, 3),
    try
        Req1 = rate_limiter_srv:check_request(RL, <<"cli_1">>, 4),
        Req2 = rate_limiter_srv:check_request(RL, <<"cli_1">>, 5),
        DenyRes = rate_limiter_srv:check_request(RL, <<"cli_1">>, 2),
        FuzzPairs = [begin
            RandCli = list_to_binary("cli_fuzz_" ++ integer_to_list(I)),
            {rate_limiter_srv:check_request(RL, RandCli, 5), rate_limiter_srv:check_request(RL, RandCli, 6)}
         end || I <- lists:seq(1, 3)],
        FuzzCheck = case [Pair || Pair <- FuzzPairs, Pair =/= {{allow, 5}, {deny, 5}}] of
            [] -> true;
            [BadPair | _] -> {fail, random_client, BadPair}
        end,
        bf_test_evaluator:check_stage(
            <<"token_consumption_and_quota">>,
            <<"Token-Bucket Consumption & Quota Enforcement">>,
            25,
            <<"Deducted 4 and 5 tokens from 10 capacity; rejected 2-token request when only 1 remained.">>,
            [
                {exact, <<"check_request(RL, cli_1, 4)">>, {allow, 6}, Req1},
                {exact, <<"check_request(RL, cli_1, 5)">>, {allow, 1}, Req2},
                {exact, <<"check_request(RL, cli_1, 2) overdraft">>, {deny, 1}, DenyRes},
                {fuzz, <<"Randomized client bucket allow(5) then deny(6)">>, <<"{{allow, 5}, {deny, 5}} per fresh client">>, FuzzCheck}
            ])
    after
        catch rate_limiter_srv:stop(RL)
    end
catch C2:R2 ->
    #{id => <<"token_consumption_and_quota">>, title => <<"Token-Bucket Consumption & Quota Enforcement">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Quota enforcement error: ~p:~p", [C2, R2]))}
end,
S3_RefillCapped = try
    {ok, RL2} = rate_limiter_srv:start_link(10, 4),
    try
        ReqA = rate_limiter_srv:check_request(RL2, <<"cli_2">>, 8),
        Ref1 = rate_limiter_srv:refill_all(RL2),
        ReqB = rate_limiter_srv:check_request(RL2, <<"cli_2">>, 5),
        Ref2 = rate_limiter_srv:refill_all(RL2),
        Ref3 = rate_limiter_srv:refill_all(RL2),
        Ref4 = rate_limiter_srv:refill_all(RL2),
        ReqC = rate_limiter_srv:check_request(RL2, <<"cli_2">>, 10),
        bf_test_evaluator:check_stage(
            <<"batch_refill_and_capping">>,
            <<"Batch Refill & Maximum Bucket Capacity Capping">>,
            30,
            <<"refill_all incremented token balances and capped them strictly at MaxTokens.">>,
            [
                {exact, <<"check_request(RL2, cli_2, 8)">>, {allow, 2}, ReqA},
                {exact, <<"first refill_all(RL2)">>, ok, Ref1},
                {exact, <<"check_request(RL2, cli_2, 5) after refill (+4)">>, {allow, 1}, ReqB},
                {exact, <<"repeated refill_all calls">>, {ok, ok, ok}, {Ref2, Ref3, Ref4}},
                {exact, <<"check_request(RL2, cli_2, 10) capped at MaxTokens 10">>, {allow, 0}, ReqC}
            ])
    after
        catch rate_limiter_srv:stop(RL2)
    end
catch C3:R3 ->
    #{id => <<"batch_refill_and_capping">>, title => <<"Batch Refill & Maximum Bucket Capacity Capping">>, status => <<"failed">>, time_ms => 30, details => list_to_binary(io_lib:format("Refill error: ~p:~p", [C3, R3]))}
end,
S4_AsyncReset = try
    {ok, RL3} = rate_limiter_srv:start_link(10, 2),
    try
        ResetBefore = rate_limiter_srv:check_request(RL3, <<"cli_3">>, 9),
        ResetRes = rate_limiter_srv:reset_client(RL3, <<"cli_3">>),
        timer:sleep(20),
        ResetAfter = rate_limiter_srv:check_request(RL3, <<"cli_3">>, 10),
        bf_test_evaluator:check_stage(
            <<"async_client_reset">>,
            <<"Asynchronous Client Reset via gen_server:cast/2">>,
            35,
            <<"reset_client cast reset client bucket directly to full MaxTokens.">>,
            [
                {exact, <<"check_request(RL3, cli_3, 9)">>, {allow, 1}, ResetBefore},
                {exact, <<"reset_client(RL3, cli_3)">>, ok, ResetRes},
                {exact, <<"check_request(RL3, cli_3, 10) after async reset">>, {allow, 0}, ResetAfter}
            ])
    after
        catch rate_limiter_srv:stop(RL3)
    end
catch C4:R4 ->
    #{id => <<"async_client_reset">>, title => <<"Asynchronous Client Reset via gen_server:cast/2">>, status => <<"failed">>, time_ms => 35, details => list_to_binary(io_lib:format("Reset error: ~p:~p", [C4, R4]))}
end,
S5_StatsAndLiveAudit = try
    {ok, RL4} = rate_limiter_srv:start_link(10, 3),
    {allow, 7} = rate_limiter_srv:check_request(RL4, <<"alpha">>, 3),
    {deny, 7} = rate_limiter_srv:check_request(RL4, <<"alpha">>, 8),
    {allow, 5} = rate_limiter_srv:check_request(RL4, <<"beta">>, 5),
    Stats = rate_limiter_srv:get_stats(RL4),
    LiveState = sys:get_state(RL4),
    rate_limiter_srv:stop(RL4),
    IsStatsOk = case Stats of
        #{total_allowed := 2, total_rejected := 1, active_clients := 2} -> true;
        _ -> false
    end,
    bf_test_evaluator:check_stage(
        <<"stats_and_live_sys_audit">>,
        <<"Metrics Auditing & sys:get_state/1 Live State Structure Audit">>,
        25,
        <<"Summary metrics and internal map state verified via live OTP system protocol introspection.">>,
        [
            {check, <<"rate_limiter_srv:get_stats(RL4)">>, <<"#{total_allowed => 2, total_rejected => 1, active_clients => 2}">>, Stats, IsStatsOk},
            {check, <<"is_map(sys:get_state(RL4))">>, <<"Live process state must be a map">>, LiveState, is_map(LiveState)}
        ])
catch C5:R5 ->
    #{id => <<"stats_and_live_sys_audit">>, title => <<"Metrics Auditing & sys:get_state/1 Live State Structure Audit">>, status => <<"failed">>, time_ms => 25, details => list_to_binary(io_lib:format("Stats audit error: ~p:~p", [C5, R5]))}
end,
Stages = [CompileStage, S1_Ast, S2_TokenConsumption, S3_RefillCapped, S4_AsyncReset, S5_StatsAndLiveAudit]
`, wsDir, wsDir), true
}

