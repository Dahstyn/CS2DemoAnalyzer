package main

import (
	"context"
	"cs2demoanalyzer/dto"
	"os"

	ex "github.com/markus-wa/demoinfocs-golang/v5/examples"
	demoinfocs "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/common"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	msg "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/msg"
)

func addStartingTeam(round dto.Round, players []dto.Player) {
	for _, economy := range round.PlayerEconomy {
		for i := range players {
			if players[i].ID == economy.ID {
				players[i].StartingTeam = economy.Team
				break
			}
		}
	}
}

func updatePlayerStats(players []dto.Player, participants []*common.Player, roundCount int, headshotkills map[int]int, hasOvertime bool) {
	for _, p := range participants {
		for i := range players {
			if p != nil && p.Entity != nil {
				if p.UserID == players[i].ID {
					var kd float32
					var hsp float32 = 0
					var adr float32 = 0
					if p.Kills() > 0 {
						hsp = float32(headshotkills[p.UserID]) / float32(p.Kills()) * 100
					}
					if p.Deaths() > 0 {
						if hasOvertime {
							kd = float32(p.Kills()) / float32(p.Deaths())
						} else {
							kd = float32(p.Kills()*100/p.Deaths()) / 100
						}
					} else {
						kd = float32(p.Kills())
					}
					if roundCount > 0 {
						adr = float32(p.TotalDamage()) / float32(roundCount)
					}
					players[i].Stats = &dto.Stats{
						Kills:         p.Kills(),
						Deaths:        p.Deaths(),
						Assists:       p.Assists(),
						Damage:        p.TotalDamage(),
						UtilityDamage: p.UtilityDamage(),
						MVPs:          p.MVPs(),
						ADR:           adr,
						KD:            kd,
						HSPercentage:  hsp,
					}
				}
			}

		}
	}
}

func parse(demoPath string) (dto.MatchData, error) {
	var matchData dto.MatchData
	var finalScore dto.Score
	var halftimeScore dto.Score
	var mapMetadata ex.Map
	var mapName string
	var kills []dto.Kill
	var players []dto.Player
	var rounds []dto.Round
	var roundNumber int = 0
	headshotKills := make(map[int]int)
	file, err1 := os.Open(demoPath)
	if err1 != nil {
		return dto.MatchData{}, err1
	}
	defer file.Close()

	parser := demoinfocs.NewParser(file)

	defer parser.Close()

	parser.RegisterNetMessageHandler(func(message *msg.CSVCMsg_ServerInfo) {
		mapName = message.GetMapName()
		mapMetadata = ex.GetMapMetadata(mapName)

	})
	parser.RegisterEventHandler(func(con events.PlayerConnect) {
		player := mapPlayer(con.Player)
		players = append(players, player)
	})

	parser.RegisterEventHandler(func(rs events.RoundStart) {
		roundNumber++
		round := mapRoundStart(roundNumber)
		for _, player := range parser.GameState().Participants().Playing() {
			round.PlayerEconomy = append(round.PlayerEconomy, mapPlayerEconomy(player))
		}
		if roundNumber == 1 {
			addStartingTeam(round, players)
		}
		if roundNumber == 13 {
			ctHalftimeScore := parser.GameState().TeamCounterTerrorists().Score()
			tHalftimeScore := parser.GameState().TeamTerrorists().Score()
			halftimeScore = mapScore(ctHalftimeScore, tHalftimeScore)
		}
		rounds = append(rounds, round)
	})
	parser.RegisterEventHandler(func(re events.RoundEnd) {
		rounds[roundNumber-1].Winner = mapTeam(re.Winner)
		rounds[roundNumber-1].RoundEndReason = mapRoundEndReason(re.Reason)
	})

	parser.RegisterEventHandler(func(event events.Kill) {
		if event.Victim == nil {
			return
		}
		kill := dto.Kill{
			HasKiller:      event.Killer != nil && event.Victim != event.Killer,
			Victim:         mapPlayer(event.Victim),
			VictimPosition: mapPosition(event.Victim.Position(), mapMetadata),
			Weapon:         mapWeapon(event.Weapon),
			RoundNumber:    roundNumber,
		}
		if kill.HasKiller {
			kill.Killer = mapPlayer(event.Killer)
			kill.KillerPosition = mapPosition(event.Killer.Position(), mapMetadata)
			if event.IsHeadshot && event.Killer.Team != event.Victim.Team {
				headshotKills[event.Killer.UserID]++
			}
		}

		kills = append(kills, kill)
	})

	parser.RegisterEventHandler(func(e events.AnnouncementWinPanelMatch) {
		ctScore := parser.GameState().TeamCounterTerrorists().Score()
		tScore := parser.GameState().TeamTerrorists().Score()
		hasOvertime := ctScore+tScore > 24
		updatePlayerStats(players, parser.GameState().Participants().All(), roundNumber, headshotKills, hasOvertime)
	})

	err1 = parser.ParseToEnd(context.Background())
	if err1 != nil {
		return dto.MatchData{}, err1
	}

	ctScore := parser.GameState().TeamCounterTerrorists().Score()
	tScore := parser.GameState().TeamTerrorists().Score()
	finalScore = mapScore(ctScore, tScore)
	matchData = dto.MatchData{
		FinalScore:    finalScore,
		HalftimeScore: halftimeScore,
		Map:           mapName,
		Players:       players,
		Kills:         kills,
		Rounds:        rounds,
	}

	return matchData, nil
}
