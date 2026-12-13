package main

import (
	"cs2demoanalyzer/dto"
	"fmt"

	"github.com/golang/geo/r3"
	ex "github.com/markus-wa/demoinfocs-golang/v6/examples"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func mapPosition(position r3.Vector, mapMetadata ex.Map) dto.Pos {
	x, y := mapMetadata.TranslateScale(position.X, position.Y)
	return dto.Pos{
		X: x,
		Y: y,
	}
}
func mapWeapon(weapon *common.Equipment) string {
	if weapon == nil {
		return "Unknown"
	}
	return weapon.String()
}
func mapTeam(t common.Team) dto.Team {
	switch t {
	case common.TeamCounterTerrorists:
		return dto.TeamCT
	case common.TeamTerrorists:
		return dto.TeamT
	case common.TeamSpectators:
		return dto.TeamSpectator
	case common.TeamUnassigned:
		return dto.TeamUnassigned
	default:
		return dto.TeamUnassigned
	}
}
func mapPlayerEconomy(p *common.Player) dto.PlayerEconomy {
	return dto.PlayerEconomy{
		ID:    p.UserID,
		Team:  mapTeam(p.Team),
		Money: p.Money(),
	}
}

func mapPlayer(p *common.Player) dto.Player {
	if p == nil {
		return dto.Player{}
	}
	return dto.Player{
		ID:        p.UserID,
		Name:      p.Name,
		SteamID64: fmt.Sprintf("https://steamcommunity.com/profiles/%d", p.SteamID64),
	}
}
func mapRoundStart(roundNumber int) dto.Round {
	return dto.Round{
		RoundNumber:   roundNumber,
		PlayerEconomy: []dto.PlayerEconomy{},
	}
}
func mapScore(ctScore int, tScore int) dto.Score {
	totalRounds := ctScore + tScore
	sideSwitches := 0
	if totalRounds >= 13 {
		sideSwitches++
	}
	if totalRounds >= 28 {
		sideSwitches += 1 + (totalRounds-28)/6
	}
	if (sideSwitches % 2) != 0 {
		ctScore, tScore = tScore, ctScore
	}
	return dto.Score{
		TeamStartingCT: ctScore,
		TeamStartingT:  tScore,
	}
}

func mapRoundEndReason(r events.RoundEndReason) dto.RoundEndReason {
	switch r {
	case events.RoundEndReasonStillInProgress:
		return dto.RoundEndReasonStillInProgress
	case events.RoundEndReasonTargetBombed:
		return dto.RoundEndReasonTargetBombed
	case events.RoundEndReasonVIPEscaped:
		return dto.RoundEndReasonVIPEscaped
	case events.RoundEndReasonVIPKilled:
		return dto.RoundEndReasonVIPKilled
	case events.RoundEndReasonTerroristsEscaped:
		return dto.RoundEndReasonTerroristsEscaped
	case events.RoundEndReasonCTStoppedEscape:
		return dto.RoundEndReasonCTStoppedEscape
	case events.RoundEndReasonTerroristsStopped:
		return dto.RoundEndReasonTerroristsStopped
	case events.RoundEndReasonBombDefused:
		return dto.RoundEndReasonBombDefused
	case events.RoundEndReasonCTWin:
		return dto.RoundEndReasonCTWin
	case events.RoundEndReasonTerroristsWin:
		return dto.RoundEndReasonTerroristsWin
	case events.RoundEndReasonDraw:
		return dto.RoundEndReasonDraw
	case events.RoundEndReasonHostagesRescued:
		return dto.RoundEndReasonHostagesRescued
	case events.RoundEndReasonTargetSaved:
		return dto.RoundEndReasonTargetSaved
	case events.RoundEndReasonHostagesNotRescued:
		return dto.RoundEndReasonHostagesNotRescued
	case events.RoundEndReasonTerroristsNotEscaped:
		return dto.RoundEndReasonTerroristsNotEscaped
	case events.RoundEndReasonVIPNotEscaped:
		return dto.RoundEndReasonVIPNotEscaped
	case events.RoundEndReasonGameStart:
		return dto.RoundEndReasonGameStart
	case events.RoundEndReasonTerroristsSurrender:
		return dto.RoundEndReasonTerroristsSurrender
	case events.RoundEndReasonCTSurrender:
		return dto.RoundEndReasonCTSurrender
	case events.RoundEndReasonTerroristsPlanted:
		return dto.RoundEndReasonTerroristsPlanted
	case events.RoundEndReasonCTsReachedHostage:
		return dto.RoundEndReasonCTsReachedHostage
	default:
		return dto.RoundEndReasonStillInProgress
	}
}
